package polling

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"testing"
	"time"

	"github.com/twsnmp/twsnmpfk/datastore"
)

func generateSelfSignedCert(t *testing.T) tls.Certificate {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("create cert: %v", err)
	}
	return tls.Certificate{
		Certificate: [][]byte{der},
		PrivateKey:  priv,
	}
}

func runLocalTLSHandshake(t *testing.T, serverCurves []tls.CurveID, clientCurves []tls.CurveID) tls.ConnectionState {
	t.Helper()
	cert := generateSelfSignedCert(t)
	srvConf := &tls.Config{
		Certificates:     []tls.Certificate{cert},
		MinVersion:       tls.VersionTLS13,
		CurvePreferences: serverCurves,
	}
	ln, err := tls.Listen("tcp", "127.0.0.1:0", srvConf)
	if err != nil {
		t.Fatalf("tls.Listen: %v", err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		if tlsConn, ok := conn.(*tls.Conn); ok {
			_ = tlsConn.Handshake()
		}
	}()

	cliConf := &tls.Config{
		InsecureSkipVerify: true,
		CurvePreferences:   clientCurves,
	}
	conn, err := tls.Dial("tcp", ln.Addr().String(), cliConf)
	if err != nil {
		t.Fatalf("tls.Dial: %v", err)
	}
	defer conn.Close()
	return conn.ConnectionState()
}

func TestTLSPQCReadiness(t *testing.T) {
	// 1. PQC key exchange (X25519MLKEM768)
	csPQC := runLocalTLSHandshake(t, nil, nil)
	pe := &datastore.PollingEnt{
		Result: make(map[string]interface{}),
	}
	getTLSConnectioStateInfo(pe, "127.0.0.1", &csPQC)

	if pe.Result["pqcKex"] != true {
		t.Fatalf("expected pqcKex=true, got %v (kex=%v)", pe.Result["pqcKex"], pe.Result["keyExchange"])
	}
	if pe.Result["pqcStatus"] != "kex" {
		t.Fatalf("expected pqcStatus=kex, got %v", pe.Result["pqcStatus"])
	}
	if !evaluatePQCMode(pe, &csPQC, "") {
		t.Errorf("evaluatePQCMode('') expected true, error=%v", pe.Result["error"])
	}
	if !evaluatePQCMode(pe, &csPQC, "X25519MLKEM768") {
		t.Errorf("evaluatePQCMode('X25519MLKEM768') expected true, error=%v", pe.Result["error"])
	}
	if evaluatePQCMode(pe, &csPQC, "full") {
		t.Errorf("evaluatePQCMode('full') expected false for ECDSA cert")
	}

	// 2. Classical key exchange (X25519)
	csClassical := runLocalTLSHandshake(t, []tls.CurveID{tls.X25519}, []tls.CurveID{tls.X25519})
	pe2 := &datastore.PollingEnt{
		Result: make(map[string]interface{}),
	}
	getTLSConnectioStateInfo(pe2, "127.0.0.1", &csClassical)

	if pe2.Result["pqcKex"] != false {
		t.Fatalf("expected pqcKex=false, got %v", pe2.Result["pqcKex"])
	}
	if pe2.Result["pqcStatus"] != "none" {
		t.Fatalf("expected pqcStatus=none, got %v", pe2.Result["pqcStatus"])
	}
	if evaluatePQCMode(pe2, &csClassical, "kex") {
		t.Errorf("evaluatePQCMode('kex') expected false for classical X25519")
	}
}
