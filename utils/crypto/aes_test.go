package utils

import (
	"bytes"
	"encoding/hex"
	"testing"
)

var plaintext = "Hello pibigstar"
var key = "11111111111111111111111111111111"
var iv = "1234567890123456"

func TestAesCbc(t *testing.T) {
	r, err := AesCbcEncrypt([]byte(plaintext), []byte(key), []byte(iv))
	if err != nil {
		t.Fatal(err)
	}
	t.Log("AES CBC Encrypt: ", hex.EncodeToString(r))

	r, err = AesCbcDecrypt(r, []byte(key), []byte(iv))
	if err != nil {
		t.Fatal(err)
	}
	if string(r) != plaintext {
		t.Fatalf("解密结果与原文不一致: %q", string(r))
	}
	t.Log("AES CBC Decrypt: ", string(r))
}

func TestAesCfb(t *testing.T) {
	encryptStr, err := AesCfbEncrypt([]byte(plaintext), []byte(key), []byte(iv))
	if err != nil {
		t.Fatal(err)
	}
	t.Log("AES CFB Encrypt: ", hex.EncodeToString(encryptStr))

	decryptStr, err := AesCfbDecrypt(encryptStr, []byte(key), []byte(iv))
	if err != nil {
		t.Fatal(err)
	}
	if string(decryptStr) != plaintext {
		t.Fatalf("解密结果与原文不一致: %q", string(decryptStr))
	}
	t.Log("AES CFB Decrypt: ", string(decryptStr))
}

func TestAesEncryptWithSalt(t *testing.T) {
	cipherText, err := AesEncryptWithSalt([]byte(plaintext), []byte(key), Pkcs5DefaultIter, Pkcs5DefaultMagic, nil)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(cipherText, []byte(plaintext)) {
		t.Fatal("密文中不应包含明文")
	}

	result, err := AesDecryptWithSalt(cipherText, []byte(key), Pkcs5DefaultIter, Pkcs5DefaultMagic, nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != plaintext {
		t.Fatalf("解密结果与原文不一致: %q", string(result))
	}
}

func TestAesInvalidParams(t *testing.T) {
	if _, err := AesCbcEncrypt([]byte(plaintext), []byte(key), []byte("short")); err != ErrIVLength {
		t.Fatalf("IV 长度不足应返回 ErrIVLength，实际: %v", err)
	}
	if _, err := AesCbcEncrypt([]byte(plaintext), []byte("123"), []byte(iv)); err != ErrKeyLength {
		t.Fatalf("Key 长度非法应返回 ErrKeyLength，实际: %v", err)
	}
	if _, err := AesCbcDecrypt([]byte("not a block"), []byte(key), []byte(iv)); err != ErrCipherText {
		t.Fatalf("密文长度非法应返回 ErrCipherText，实际: %v", err)
	}
	if _, err := AesDecryptWithSalt([]byte("short"), []byte(key), Pkcs5DefaultIter, Pkcs5DefaultMagic, nil); err != ErrCipherText {
		t.Fatalf("带 salt 的密文长度不足应返回 ErrCipherText，实际: %v", err)
	}
}
