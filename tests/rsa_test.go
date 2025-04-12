package tests

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"testing"
)

func TestRSA(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 4096)
	if err != nil {
		t.Fatalf("Error generating private key: %v", err)
	}
	publicKey := privateKey.PublicKey

	publicKeyPem, err := marshalPublicKeyToPEM(&publicKey)
	if err != nil {
		t.Fatalf("Error marshaling public key: %v", err)
	}
	publicKeyStr := base64.StdEncoding.EncodeToString(publicKeyPem)
	t.Log("Public key len:", len(publicKeyPem))
	t.Log("Public key:", publicKeyStr)

	privateKeyPem, err := marshalPrivateKeyToPEM(privateKey)
	if err != nil {
		t.Fatalf("Error marshaling private key: %v", err)
	}
	privateKeyStr := base64.StdEncoding.EncodeToString(privateKeyPem)
	t.Log("Private key len:", len(privateKeyPem))
	t.Log("Private key:", privateKeyStr)

	encryptedBytes, err := rsa.EncryptOAEP(
		sha256.New(),
		rand.Reader,
		&publicKey,
		[]byte("HELLO WORLD!"), // Message to encrypt
		nil)
	if err != nil {
		t.Fatalf("Error encrypting message: %v", err)
	}
	t.Log("Encrypted message:", hex.EncodeToString(encryptedBytes))

	decryptedBytes, err := privateKey.Decrypt(nil, encryptedBytes, &rsa.OAEPOptions{Hash: crypto.SHA256})
	if err != nil {
		t.Fatalf("Error decrypting message: %v", err)
	}
	t.Log("Decrypted message:", string(decryptedBytes))
}

func marshalPublicKeyToPEM(publicKey *rsa.PublicKey) ([]byte, error) {
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return nil, fmt.Errorf("error marshalling public key: %w", err)
	}
	return pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	}), nil
}

func marshalPrivateKeyToPEM(privateKey *rsa.PrivateKey) ([]byte, error) {
	privateKeyBytes, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("error marshalling private key: %w", err)
	}
	return pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privateKeyBytes,
	}), nil
}
