package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func ecrireCode(t *testing.T, chemin, code string, exp time.Time) {
	t.Helper()
	if err := os.WriteFile(chemin, []byte(code+" "+strconv.FormatInt(exp.Unix(), 10)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestConsommerCodeAppairage(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "appairage")
	ecrireCode(t, chemin, "8F2K41QXZM", time.Now().Add(2*time.Minute))
	if consommerCodeAppairage(chemin, "8F2K41QXZN") == nil {
		t.Fatal("un code faux doit être refusé")
	}
	if _, err := os.Stat(chemin); err != nil {
		t.Fatal("un code faux ne doit pas effacer le bon")
	}
	// Minuscules et espaces : le code se tape aussi à la main.
	if err := consommerCodeAppairage(chemin, " 8f2k41qxzm "); err != nil {
		t.Fatalf("le bon code doit passer : %v", err)
	}
	if consommerCodeAppairage(chemin, "8F2K41QXZM") == nil {
		t.Fatal("un code ne sert qu'une fois")
	}
	ecrireCode(t, chemin, "8F2K41QXZM", time.Now().Add(-time.Second))
	if consommerCodeAppairage(chemin, "8F2K41QXZM") == nil {
		t.Fatal("un code expiré doit être refusé")
	}
	if _, err := os.Stat(chemin); !os.IsNotExist(err) {
		t.Fatal("un code expiré doit être effacé")
	}
	os.WriteFile(chemin, []byte("COURT 123\n"), 0o600)
	if consommerCodeAppairage(chemin, "COURT") == nil {
		t.Fatal("un fichier mal formé doit être refusé")
	}
}

func TestEmpreinteCertificat(t *testing.T) {
	cle, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	modele := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "kvm"},
		NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, modele, modele, &cle.PublicKey, cle)
	if err != nil {
		t.Fatal(err)
	}
	chemin := filepath.Join(t.TempDir(), "server.crt")
	os.WriteFile(chemin, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600)
	fp, err := EmpreinteCertificat(chemin)
	somme := sha256.Sum256(der)
	if err != nil || fp != hex.EncodeToString(somme[:]) || len(fp) != 64 {
		t.Fatalf("empreinte %q, %v", fp, err)
	}
	os.WriteFile(chemin, []byte("rien"), 0o600)
	if _, err := EmpreinteCertificat(chemin); err == nil {
		t.Fatal("un fichier sans certificat doit être refusé")
	}
}
