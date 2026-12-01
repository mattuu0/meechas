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

// 秘密鍵の PEM を作る。
func newPrivateKeyPEM(t *testing.T) string {
	t.Helper()
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func TestLoadPublicKey_環境変数のPEMを読める(t *testing.T) {
	pemText := newPrivateKeyPEM(t)

	if _, err := loadPrivateKey(pemText, ""); err != nil {
		t.Fatalf("読み込めることを期待しましたが、エラーでした: %v", err)
	}
}

func TestLoadPublicKey_改行をバックスラッシュnで書いても読める(t *testing.T) {
	pemText := strings.ReplaceAll(strings.TrimSpace(newPrivateKeyPEM(t)), "\n", `\n`)

	if _, err := loadPrivateKey(pemText, ""); err != nil {
		t.Fatalf("読み込めることを期待しましたが、エラーでした: %v", err)
	}
}

func TestLoadPublicKey_環境変数が無ければファイルを読む(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private.pem")
	if err := os.WriteFile(path, []byte(newPrivateKeyPEM(t)), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := loadPrivateKey("", path); err != nil {
		t.Fatalf("読み込めることを期待しましたが、エラーでした: %v", err)
	}
}

func TestLoadPublicKey_どちらも無ければエラー(t *testing.T) {
	if _, err := loadPrivateKey("", filepath.Join(t.TempDir(), "none.pem")); err == nil {
		t.Fatal("エラーを期待しましたが、成功しました")
	}
}
