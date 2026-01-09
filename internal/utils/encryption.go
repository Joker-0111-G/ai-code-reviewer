package utils

import (
	"ai-code-reviewer/internal/config"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
)

// Encrypt 使用 AES-GCM 加密字符串
func Encrypt(stringToEncrypt string) (string, error) {
	key := []byte(config.Cfg.Crypto.AESKey)
	plaintext := []byte(stringToEncrypt)

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	// GCM 是一种推荐的认证加密模式
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	// Nonce 是一个随机数，确保每次加密都不同
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	// Seal 将 nonce、plaintext 和 GCM 结合起来生成密文
	// nonce 作为密文的前缀，以便解密时使用
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return hex.EncodeToString(ciphertext), nil
}

// Decrypt 使用 AES-GCM 解密字符串
func Decrypt(encryptedString string) (string, error) {
	key := []byte(config.Cfg.Crypto.AESKey)
	ciphertext, err := hex.DecodeString(encryptedString)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	// 从密文中分离 nonce 和实际的密文
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]

	// Open 验证密文并在成功时返回明文
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
