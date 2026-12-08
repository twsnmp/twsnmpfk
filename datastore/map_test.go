package datastore

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"os"
	"strings"
	"sync"
	"testing"

	"go.etcd.io/bbolt"
	"golang.org/x/crypto/ssh"
)

func TestSSHKeyGenerationAndCompatibility(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	td, err := os.MkdirTemp("", "twsnmpfk_sshkey_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	Init(ctx, td, wg)
	defer func() {
		cancel()
		CloseDB()
	}()

	// 1. Verify newly generated Ed25519 key
	kb := GenSSHPrivateKey()
	if len(kb) == 0 {
		t.Fatal("GenSSHPrivateKey returned empty bytes")
	}

	pemBytes := GetPrivateKey(true)
	if !bytes.Contains(pemBytes, []byte("BEGIN PRIVATE KEY")) {
		t.Fatalf("expected PKCS#8 PRIVATE KEY PEM header, got:\n%s", string(pemBytes))
	}

	signer, err := ssh.ParsePrivateKey(pemBytes)
	if err != nil {
		t.Fatalf("ssh.ParsePrivateKey(ed25519) failed: %v", err)
	}
	if signer.PublicKey().Type() != ssh.KeyAlgoED25519 {
		t.Fatalf("expected key type %q, got %q", ssh.KeyAlgoED25519, signer.PublicKey().Type())
	}

	pubStr, err := GetSSHPublicKey()
	if err != nil {
		t.Fatalf("GetSSHPublicKey(ed25519) failed: %v", err)
	}
	if !strings.HasPrefix(pubStr, ssh.KeyAlgoED25519+" ") {
		t.Fatalf("expected public key to start with %q, got %q", ssh.KeyAlgoED25519, pubStr)
	}
	pubKey, _, _, _, err := ssh.ParseAuthorizedKey([]byte(pubStr))
	if err != nil {
		t.Fatalf("ssh.ParseAuthorizedKey(ed25519) failed: %v", err)
	}
	if !bytes.Equal(signer.PublicKey().Marshal(), pubKey.Marshal()) {
		t.Fatal("Ed25519 public key mismatch between signer and GetSSHPublicKey")
	}

	// 2. Verify backward compatibility with existing PKCS#1 RSA key
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	rsaDER := x509.MarshalPKCS1PrivateKey(rsaKey)
	if err := db.Batch(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("config"))
		return b.Put([]byte("sshdPrivateKey"), rsaDER)
	}); err != nil {
		t.Fatal(err)
	}

	rsaPEM := GetPrivateKey(true)
	if !bytes.Contains(rsaPEM, []byte("BEGIN RSA PRIVATE KEY")) {
		t.Fatalf("expected RSA PRIVATE KEY PEM header, got:\n%s", string(rsaPEM))
	}

	rsaSigner, err := ssh.ParsePrivateKey(rsaPEM)
	if err != nil {
		t.Fatalf("ssh.ParsePrivateKey(rsa) failed: %v", err)
	}
	if rsaSigner.PublicKey().Type() != ssh.KeyAlgoRSA {
		t.Fatalf("expected key type %q, got %q", ssh.KeyAlgoRSA, rsaSigner.PublicKey().Type())
	}

	rsaPubStr, err := GetSSHPublicKey()
	if err != nil {
		t.Fatalf("GetSSHPublicKey(rsa) failed: %v", err)
	}
	if !strings.HasPrefix(rsaPubStr, ssh.KeyAlgoRSA+" ") {
		t.Fatalf("expected public key to start with %q, got %q", ssh.KeyAlgoRSA, rsaPubStr)
	}
	rsaPubKey, _, _, _, err := ssh.ParseAuthorizedKey([]byte(rsaPubStr))
	if err != nil {
		t.Fatalf("ssh.ParseAuthorizedKey(rsa) failed: %v", err)
	}
	if !bytes.Equal(rsaSigner.PublicKey().Marshal(), rsaPubKey.Marshal()) {
		t.Fatal("RSA public key mismatch between signer and GetSSHPublicKey")
	}
}
