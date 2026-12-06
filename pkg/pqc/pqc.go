package pqc

import (
	"crypto/tls"
	"crypto/x509"
	"strings"
)

// TLSVersionName returns a human-readable TLS protocol version string.
func TLSVersionName(version uint16) string {
	switch version {
	case 0x0300:
		return "SSLv3"
	case tls.VersionTLS10:
		return "TLSv1.0"
	case tls.VersionTLS11:
		return "TLSv1.1"
	case tls.VersionTLS12:
		return "TLSv1.2"
	case tls.VersionTLS13:
		return "TLSv1.3"
	default:
		return "Unknown"
	}
}

// IsPQCCurveID reports whether the TLS CurveID / NamedGroup uses post-quantum cryptography.
func IsPQCCurveID(id tls.CurveID) bool {
	switch id {
	case tls.X25519MLKEM768, tls.SecP256r1MLKEM768, tls.SecP384r1MLKEM1024, tls.MLKEM1024:
		return true
	default:
		return false
	}
}

// IsPQCSignatureAlgorithm reports whether an X.509 signature algorithm is post-quantum.
func IsPQCSignatureAlgorithm(algo x509.SignatureAlgorithm) bool {
	switch algo {
	case x509.MLDSA44, x509.MLDSA65, x509.MLDSA87:
		return true
	default:
		return false
	}
}

// ParsePQCCurveID resolves a PQC CurveID from a polling script specification.
func ParsePQCCurveID(script string) (tls.CurveID, bool) {
	switch strings.ToLower(strings.TrimSpace(script)) {
	case "x25519mlkem768":
		return tls.X25519MLKEM768, true
	case "secp256r1mlkem768":
		return tls.SecP256r1MLKEM768, true
	case "secp384r1mlkem1024":
		return tls.SecP384r1MLKEM1024, true
	case "mlkem1024":
		return tls.MLKEM1024, true
	default:
		return 0, false
	}
}

// EvaluatePQC inspects a TLS connection state and leaf certificate for PQC readiness.
func EvaluatePQC(cs *tls.ConnectionState, cert *x509.Certificate) (keyExchange string, pqcKex bool, sigAlg string, pqcCert bool, pqcStatus string) {
	if cs != nil {
		if cs.CurveID != 0 {
			keyExchange = cs.CurveID.String()
		} else {
			keyExchange = "None"
		}
		pqcKex = IsPQCCurveID(cs.CurveID)
	}
	if cert != nil {
		sigAlg = cert.SignatureAlgorithm.String()
		pqcCert = cert.PublicKeyAlgorithm == x509.MLDSA || IsPQCSignatureAlgorithm(cert.SignatureAlgorithm)
	}
	switch {
	case pqcKex && pqcCert:
		pqcStatus = "full"
	case pqcKex:
		pqcStatus = "kex"
	case pqcCert:
		pqcStatus = "cert"
	default:
		pqcStatus = "none"
	}
	return keyExchange, pqcKex, sigAlg, pqcCert, pqcStatus
}
