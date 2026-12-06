package pqc

import (
	"crypto/tls"
	"crypto/x509"
	"testing"
)

func TestTLSVersionName(t *testing.T) {
	tests := []struct {
		version uint16
		want    string
	}{
		{0x0300, "SSLv3"},
		{tls.VersionTLS10, "TLSv1.0"},
		{tls.VersionTLS11, "TLSv1.1"},
		{tls.VersionTLS12, "TLSv1.2"},
		{tls.VersionTLS13, "TLSv1.3"},
		{0, "Unknown"},
	}
	for _, tc := range tests {
		if got := TLSVersionName(tc.version); got != tc.want {
			t.Errorf("TLSVersionName(%#x) = %q, want %q", tc.version, got, tc.want)
		}
	}
}

func TestIsPQCCurveID(t *testing.T) {
	pqcCurves := []tls.CurveID{
		tls.X25519MLKEM768,
		tls.SecP256r1MLKEM768,
		tls.SecP384r1MLKEM1024,
		tls.MLKEM1024,
	}
	for _, c := range pqcCurves {
		if !IsPQCCurveID(c) {
			t.Errorf("IsPQCCurveID(%v) = false, want true", c)
		}
	}
	if IsPQCCurveID(tls.X25519) {
		t.Errorf("IsPQCCurveID(X25519) = true, want false")
	}
}

func TestParsePQCCurveID(t *testing.T) {
	if c, ok := ParsePQCCurveID(" X25519MLKEM768 "); !ok || c != tls.X25519MLKEM768 {
		t.Errorf("ParsePQCCurveID(X25519MLKEM768) = (%v, %v), want (%v, true)", c, ok, tls.X25519MLKEM768)
	}
	if _, ok := ParsePQCCurveID("full"); ok {
		t.Errorf("ParsePQCCurveID(full) = true, want false")
	}
}

func TestIsPQCSignatureAlgorithm(t *testing.T) {
	for _, alg := range []x509.SignatureAlgorithm{x509.MLDSA44, x509.MLDSA65, x509.MLDSA87} {
		if !IsPQCSignatureAlgorithm(alg) {
			t.Errorf("IsPQCSignatureAlgorithm(%v) = false, want true", alg)
		}
	}
	if IsPQCSignatureAlgorithm(x509.SHA256WithRSA) {
		t.Errorf("IsPQCSignatureAlgorithm(SHA256WithRSA) = true, want false")
	}
}

func TestEvaluatePQC(t *testing.T) {
	classicalCert := &x509.Certificate{
		SignatureAlgorithm: x509.ECDSAWithSHA256,
		PublicKeyAlgorithm: x509.ECDSA,
	}
	pqcCert := &x509.Certificate{
		SignatureAlgorithm: x509.MLDSA65,
		PublicKeyAlgorithm: x509.MLDSA,
	}

	tests := []struct {
		name       string
		cs         *tls.ConnectionState
		cert       *x509.Certificate
		wantKex    bool
		wantCert   bool
		wantStatus string
	}{
		{
			name:       "none",
			cs:         &tls.ConnectionState{CurveID: tls.X25519},
			cert:       classicalCert,
			wantKex:    false,
			wantCert:   false,
			wantStatus: "none",
		},
		{
			name:       "kex only",
			cs:         &tls.ConnectionState{CurveID: tls.X25519MLKEM768},
			cert:       classicalCert,
			wantKex:    true,
			wantCert:   false,
			wantStatus: "kex",
		},
		{
			name:       "cert only",
			cs:         &tls.ConnectionState{CurveID: tls.X25519},
			cert:       pqcCert,
			wantKex:    false,
			wantCert:   true,
			wantStatus: "cert",
		},
		{
			name:       "full",
			cs:         &tls.ConnectionState{CurveID: tls.X25519MLKEM768},
			cert:       pqcCert,
			wantKex:    true,
			wantCert:   true,
			wantStatus: "full",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, pqcKex, _, pqcC, status := EvaluatePQC(tc.cs, tc.cert)
			if pqcKex != tc.wantKex || pqcC != tc.wantCert || status != tc.wantStatus {
				t.Errorf("got (%v, %v, %q), want (%v, %v, %q)", pqcKex, pqcC, status, tc.wantKex, tc.wantCert, tc.wantStatus)
			}
		})
	}
}
