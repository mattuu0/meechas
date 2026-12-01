package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 公開鍵の PEM を作る。
func newPublicKeyPEM(t *testing.T) string {
	t.Helper()
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
}

func TestLoadPublicKey_環境変数のPEMを読める(t *testing.T) {
	pemText := newPublicKeyPEM(t)

	if _, err := loadPublicKey(pemText, ""); err != nil {
		t.Fatalf("読み込めることを期待しましたが、エラーでした: %v", err)
	}
}

func TestLoadPublicKey_改行をバックスラッシュnで書いても読める(t *testing.T) {
	pemText := strings.ReplaceAll(strings.TrimSpace(newPublicKeyPEM(t)), "\n", `\n`)

	if _, err := loadPublicKey(pemText, ""); err != nil {
		t.Fatalf("読み込めることを期待しましたが、エラーでした: %v", err)
	}
}

func TestLoadPublicKey_環境変数が無ければファイルを読む(t *testing.T) {
	path := filepath.Join(t.TempDir(), "public.pem")
	if err := os.WriteFile(path, []byte(newPublicKeyPEM(t)), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := loadPublicKey("", path); err != nil {
		t.Fatalf("読み込めることを期待しましたが、エラーでした: %v", err)
	}
}

func TestLoadPublicKey_どちらも無ければエラー(t *testing.T) {
	if _, err := loadPublicKey("", filepath.Join(t.TempDir(), "none.pem")); err == nil {
		t.Fatal("エラーを期待しましたが、成功しました")
	}
}
