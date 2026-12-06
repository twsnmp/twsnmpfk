package polling

// TCP/HTTP(S)/TLSのポーリングを行う。

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/twsnmp/twsnmpfk/datastore"
	"github.com/twsnmp/twsnmpfk/pkg/pqc"
)

func doPollingTCP(pe *datastore.PollingEnt) {
	n := datastore.GetNode(pe.NodeID)
	if n == nil {
		return
	}
	ok := false
	var rTime int64
	for i := 0; !ok && i <= pe.Retry; i++ {
		if i > 0 {
			time.Sleep(100 * time.Millisecond)
		}
		startTime := time.Now().UnixNano()
		conn, err := net.DialTimeout("tcp", n.IP+":"+pe.Params, time.Duration(pe.Timeout)*time.Second)
		endTime := time.Now().UnixNano()
		if err != nil {
			pe.Result["error"] = fmt.Sprintf("%v", err)
			continue
		}
		_ = conn.Close()
		rTime = endTime - startTime
		ok = true
	}
	pe.Result["rtt"] = float64(rTime)
	if ok {
		setPollingState(pe, "normal")
	} else {
		setPollingState(pe, pe.Level)
	}
}

func doPollingTLS(pe *datastore.PollingEnt) {
	n := datastore.GetNode(pe.NodeID)
	if n == nil {
		setPollingError("tls", pe, fmt.Errorf("node not found"))
		return
	}
	mode := pe.Mode
	if mode == "" {
		mode = "verify"
	}
	target := pe.Params
	if target == "" {
		target = n.IP + ":443"
	} else if !strings.Contains(target, ":") {
		target = n.IP + ":" + target
	}
	script := pe.Script
	conf := &tls.Config{
		// #nosec G402
		InsecureSkipVerify: true,
	}
	switch mode {
	case "verify":
		conf.InsecureSkipVerify = false
	case "version":
		if strings.Contains(script, "1.0") {
			conf.MinVersion = tls.VersionTLS10
			conf.MaxVersion = tls.VersionTLS10
		} else if strings.Contains(script, "1.1") {
			conf.MinVersion = tls.VersionTLS11
			conf.MaxVersion = tls.VersionTLS11
		} else if strings.Contains(script, "1.2") {
			conf.MinVersion = tls.VersionTLS12
			conf.MaxVersion = tls.VersionTLS12
		} else if strings.Contains(script, "1.3") {
			conf.MinVersion = tls.VersionTLS13
			conf.MaxVersion = tls.VersionTLS13
		}
	case "pqc":
		req := strings.TrimSpace(strings.ReplaceAll(script, "!", ""))
		if curve, ok := pqc.ParsePQCCurveID(req); ok {
			conf.CurvePreferences = []tls.CurveID{curve}
		}
	}
	d := &net.Dialer{
		Timeout: time.Duration(pe.Timeout) * time.Second,
	}
	ok := false
	var rTime int64
	var cs tls.ConnectionState
	for i := 0; !ok && i <= pe.Retry; i++ {
		startTime := time.Now().UnixNano()
		conn, err := tls.DialWithDialer(d, "tcp", target, conf)
		endTime := time.Now().UnixNano()
		if err != nil {
			pe.Result["error"] = fmt.Sprintf("%v", err)
			continue
		}
		defer conn.Close()
		rTime = endTime - startTime
		cs = conn.ConnectionState()
		ok = true
	}
	pe.Result["rtt"] = float64(rTime)
	if ok {
		host := n.Name
		if a := strings.SplitN(target, ":", 2); len(a) > 1 {
			host = a[0]
		}
		getTLSConnectioStateInfo(pe, host, &cs)
		switch mode {
		case "expire":
			var d int
			if _, err := fmt.Sscanf(script, "%d", &d); err == nil && d > 0 {
				cert := getServerCert(host, &cs)
				if cert != nil {
					na := cert.NotAfter.Unix()
					pe.Result["notafter"] = cert.NotAfter.Format("2006/01/02")
					pe.Result["issuer"] = cert.Issuer.String()
					pe.Result["subject"] = cert.Subject.String()
					ct := time.Now().AddDate(0, 0, d).Unix()
					if ct > na {
						ok = false
					}
				} else {
					ok = false
				}
			}
		case "pqc":
			ok = evaluatePQCMode(pe, &cs, script)
		}
	}
	if (ok && !strings.Contains(script, "!")) || (!ok && strings.Contains(script, "!")) {
		delete(pe.Result, "error")
		setPollingState(pe, "normal")
	} else {
		setPollingState(pe, pe.Level)
	}
}

func getServerCert(host string, cs *tls.ConnectionState) *x509.Certificate {
	for _, cl := range cs.VerifiedChains {
		for _, c := range cl {
			if c.VerifyHostname(host) == nil {
				return c
			}
		}
	}
	if ip := net.ParseIP(host); ip != nil {
		host = "[" + host + "]"
	}
	for _, c := range cs.PeerCertificates {
		if c.VerifyHostname(host) == nil {
			return c
		}
	}
	if len(cs.PeerCertificates) > 0 {
		return cs.PeerCertificates[0]
	}
	return nil
}

func evaluatePQCMode(pe *datastore.PollingEnt, cs *tls.ConnectionState, script string) bool {
	kex, _ := pe.Result["keyExchange"].(string)
	pqcKex, _ := pe.Result["pqcKex"].(bool)
	sigAlg, _ := pe.Result["signatureAlgorithm"].(string)
	pqcCert, _ := pe.Result["pqcCert"].(bool)
	pqcStatus, _ := pe.Result["pqcStatus"].(string)

	req := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(script, "!", "")))
	if targetCurve, ok := pqc.ParsePQCCurveID(req); ok {
		if cs.CurveID != targetCurve {
			pe.Result["error"] = fmt.Sprintf("tls pqc mismatch: expected %s, got %s", targetCurve.String(), kex)
			return false
		}
		return true
	}
	if req == "full" {
		if !pqcKex || !pqcCert {
			pe.Result["error"] = fmt.Sprintf("tls pqc full not supported (status=%s, kex=%s, sig=%s)", pqcStatus, kex, sigAlg)
			return false
		}
		return true
	}
	if !pqcKex {
		pe.Result["error"] = fmt.Sprintf("tls pqc kex not supported (kex=%s, version=%v)", kex, pe.Result["version"])
		return false
	}
	return true
}

func getTLSConnectioStateInfo(pe *datastore.PollingEnt, host string, cs *tls.ConnectionState) {
	pe.Result["version"] = pqc.TLSVersionName(cs.Version)
	id := fmt.Sprintf("%04x", cs.CipherSuite)
	pe.Result["cipherSuite"] = id
	pe.Result["valid"] = "false"
	cert := getServerCert(host, cs)
	kex, pqcKex, sigAlg, pqcCert, pqcStatus := pqc.EvaluatePQC(cs, cert)
	pe.Result["keyExchange"] = kex
	pe.Result["pqcKex"] = pqcKex
	pe.Result["signatureAlgorithm"] = sigAlg
	pe.Result["pqcCert"] = pqcCert
	pe.Result["pqcStatus"] = pqcStatus
	if cert != nil {
		pe.Result["issuer"] = cert.Issuer.String()
		pe.Result["subject"] = cert.Subject.String()
		pe.Result["notAfter"] = cert.NotAfter.Format("2006/01/02")
		pe.Result["subjectKeyID"] = fmt.Sprintf("%x", cert.SubjectKeyId)
		if cert.NotAfter.Unix() > time.Now().Unix() {
			pe.Result["valid"] = "true"
		}
	}
}
