package crypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"errors"
	"fmt"
)

const (
	// AESKeySizeBytes 128-bit AES 密钥长度（16 字节）
	AESKeySizeBytes = 16
)

var (
	// ErrInvalidRSAPublicKey 客户端上报的 RSA X.509 公钥无效
	ErrInvalidRSAPublicKey = errors.New("invalid client RSA X.509 public key")
	// ErrInvalidAESKey AES 密钥长度非法
	ErrInvalidAESKey = errors.New("AES key must be 16 bytes")
	// ErrInvalidCiphertext 密文长度非法或 PKCS5 填充损坏
	ErrInvalidCiphertext = errors.New("invalid AES-ECB ciphertext or padding")
)

/*
功能: GenerateAES128Key 随机生成 128-bit（16 字节）AES 会话密钥
*/
func GenerateAES128Key() ([]byte, error) {
	aesKey := make([]byte, AESKeySizeBytes)
	if _, err := rand.Read(aesKey); err != nil {
		return nil, fmt.Errorf("generate random AES key failed: %w", err)
	}
	return aesKey, nil
}

/*
功能: EncryptWithClientRSAPublicKey 使用客户端上传的 X.509 SPKI DER 公钥按 RSA/ECB/PKCS1Padding 加密数据
*/
func EncryptWithClientRSAPublicKey(x509PublicKeyDER []byte, plaintext []byte) ([]byte, error) {
	parsedKey, err := x509.ParsePKIXPublicKey(x509PublicKeyDER)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidRSAPublicKey, err)
	}
	rsaPublicKey, ok := parsedKey.(*rsa.PublicKey)
	if !ok {
		return nil, ErrInvalidRSAPublicKey
	}
	ciphertext, err := rsa.EncryptPKCS1v15(rand.Reader, rsaPublicKey, plaintext)
	if err != nil {
		return nil, fmt.Errorf("RSA PKCS1v15 encrypt failed: %w", err)
	}
	return ciphertext, nil
}

/*
提供与 SimpleKtActor 完全兼容的 AES-128/ECB/PKCS5Padding 全帧加解密能力
*/
type AESECBCodec struct {
	cipherBlock cipher.Block //Go 标准库 AES 对称加密块实例
}

/*
功能: NewAESECBCodec 基于 16 字节 AES 密钥构造编解码器
*/
func NewAESECBCodec(aesKey []byte) (*AESECBCodec, error) {
	if len(aesKey) != AESKeySizeBytes {
		return nil, ErrInvalidAESKey
	}
	cipherBlock, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, err
	}
	return &AESECBCodec{cipherBlock: cipherBlock}, nil
}

/*
功能: Encrypt 使用 AES-128/ECB/PKCS5Padding 加密明文
*/
func (aesECBCodec *AESECBCodec) Encrypt(plaintext []byte) []byte {
	blockSize := aesECBCodec.cipherBlock.BlockSize()
	paddedBytes := pkcs5Pad(plaintext, blockSize)
	ciphertext := make([]byte, len(paddedBytes))
	for offset := 0; offset < len(paddedBytes); offset += blockSize {
		aesECBCodec.cipherBlock.Encrypt(ciphertext[offset:offset+blockSize], paddedBytes[offset:offset+blockSize])
	}
	return ciphertext
}

/*
功能: Decrypt 使用 AES-128/ECB/PKCS5Padding 解密密文
*/
func (aesECBCodec *AESECBCodec) Decrypt(ciphertext []byte) ([]byte, error) {
	blockSize := aesECBCodec.cipherBlock.BlockSize()
	if len(ciphertext) == 0 || len(ciphertext)%blockSize != 0 {
		return nil, ErrInvalidCiphertext
	}
	decryptedBytes := make([]byte, len(ciphertext))
	for offset := 0; offset < len(ciphertext); offset += blockSize {
		aesECBCodec.cipherBlock.Decrypt(decryptedBytes[offset:offset+blockSize], ciphertext[offset:offset+blockSize])
	}
	return pkcs5Unpad(decryptedBytes, blockSize)
}

/*
功能: pkcs5Pad 对明文字节切片执行 PKCS5 块对齐填充
*/
func pkcs5Pad(data []byte, blockSize int) []byte {
	paddingLen := blockSize - (len(data) % blockSize)
	paddingBytes := bytes.Repeat([]byte{byte(paddingLen)}, paddingLen)
	paddedResult := make([]byte, 0, len(data)+paddingLen)
	paddedResult = append(paddedResult, data...)
	paddedResult = append(paddedResult, paddingBytes...)
	return paddedResult
}

/*
功能: pkcs5Unpad 校验并移除解密后字节切片末尾的 PKCS5 填充字节
*/
func pkcs5Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, ErrInvalidCiphertext
	}
	paddingLen := int(data[len(data)-1])
	if paddingLen <= 0 || paddingLen > blockSize || paddingLen > len(data) {
		return nil, ErrInvalidCiphertext
	}
	for i := len(data) - paddingLen; i < len(data); i++ {
		if int(data[i]) != paddingLen {
			return nil, ErrInvalidCiphertext
		}
	}
	unpaddedResult := make([]byte, len(data)-paddingLen)
	copy(unpaddedResult, data[:len(data)-paddingLen])
	return unpaddedResult, nil
}
