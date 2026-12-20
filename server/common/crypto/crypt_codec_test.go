package crypto

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"testing"
)

func TestRSAHandshakeAndAESECBCodec(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatalf("generate RSA key failed: %v", err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		t.Fatalf("marshal PKIX public key failed: %v", err)
	}

	aesKey, err := GenerateAES128Key()
	if err != nil {
		t.Fatalf("GenerateAES128Key failed: %v", err)
	}

	encryptedKey, err := EncryptWithClientRSAPublicKey(pubDER, aesKey)
	if err != nil {
		t.Fatalf("EncryptWithClientRSAPublicKey failed: %v", err)
	}

	decryptedKey, err := rsa.DecryptPKCS1v15(rand.Reader, privateKey, encryptedKey)
	if err != nil {
		t.Fatalf("client RSA decrypt failed: %v", err)
	}
	if !bytes.Equal(decryptedKey, aesKey) {
		t.Fatalf("decrypted AES key mismatch")
	}

	codec, err := NewAESECBCodec(decryptedKey)
	if err != nil {
		t.Fatalf("NewAESECBCodec failed: %v", err)
	}

	samples := [][]byte{
		{},
		[]byte("a"),
		[]byte("1234567890123456"),
		[]byte("SimpleGoActor 五子棋 AES-128-ECB-PKCS5Padding 联调测试数据包"),
	}

	for _, sample := range samples {
		cipherBytes := codec.Encrypt(sample)
		plainBytes, err := codec.Decrypt(cipherBytes)
		if err != nil {
			t.Fatalf("decrypt failed for len=%d: %v", len(sample), err)
		}
		if !bytes.Equal(plainBytes, sample) {
			t.Fatalf("plaintext mismatch for len=%d", len(sample))
		}
	}
}
