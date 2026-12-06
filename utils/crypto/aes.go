package utils

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"errors"
	"golang.org/x/crypto/pbkdf2"
	"hash"
)

const (
	Pkcs5SaltLength   = 8
	Pkcs5DefaultIter  = 2048
	EvpMaxIvLength    = 16
	Pkcs5DefaultMagic = "Salted__"
)

var (
	ErrKeyLength     = errors.New("the key length is illegal")
	ErrIVLength      = errors.New("the iv length is illegal")
	ErrCipherText    = errors.New("the cipher text is illegal")
	ErrPadding       = errors.New("the padding is illegal")
	ErrMagicNotMatch = errors.New("the magic string is not matched")
)

func AesEncryptWithSalt(plaintext, key []byte, iterCount int, magic string, h func() hash.Hash) (dst []byte, err error) {
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return nil, ErrKeyLength
	}
	if iterCount <= 0 {
		iterCount = Pkcs5DefaultIter
	}

	if h == nil {
		h = md5.New
	}

	salt := make([]byte, Pkcs5SaltLength)
	if _, err = rand.Read(salt); err != nil {
		return nil, err
	}

	sKey := pbkdf2.Key(key, salt, iterCount, len(key), h)
	sIV := pbkdf2.Key(sKey, salt, iterCount, EvpMaxIvLength, h)

	encrypted, err := AesCbcEncrypt(plaintext, sKey, sIV)
	if err != nil {
		return nil, err
	}

	dst = make([]byte, 0, len(magic)+Pkcs5SaltLength+len(encrypted))
	dst = append(dst, []byte(magic)...)
	dst = append(dst, salt...)
	dst = append(dst, encrypted...)

	return dst, nil
}

func AesDecryptWithSalt(cipherText, key []byte, iterCount int, magic string, h func() hash.Hash) (dst []byte, err error) {
	if len(cipherText) < len(magic)+Pkcs5SaltLength {
		return nil, ErrCipherText
	}
	if !bytes.Equal(cipherText[:len(magic)], []byte(magic)) {
		return nil, ErrMagicNotMatch
	}
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return nil, ErrKeyLength
	}
	if iterCount <= 0 {
		iterCount = Pkcs5DefaultIter
	}
	if h == nil {
		h = md5.New
	}
	salt := cipherText[len(magic) : len(magic)+Pkcs5SaltLength]
	sKey := pbkdf2.Key(key, salt, iterCount, len(key), h)
	sIV := pbkdf2.Key(sKey, salt, iterCount, EvpMaxIvLength, h)

	dst, err = AesCbcDecrypt(cipherText[len(magic)+Pkcs5SaltLength:], sKey, sIV)

	return dst, err
}

// CBC模式
func AesCbcEncrypt(plaintext, key, iv []byte) ([]byte, error) {
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return nil, ErrKeyLength
	}

	var block, err = aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	var blockSize = block.BlockSize()
	if len(iv) < blockSize {
		return nil, ErrIVLength
	}
	iv = iv[:blockSize]

	var src = PKCS7Padding(plaintext, blockSize)
	var dst = make([]byte, len(src))

	var mode = cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(dst, src)
	return dst, nil
}

func AesCbcDecrypt(cipherText, key, iv []byte) ([]byte, error) {
	var block, err = aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	var blockSize = block.BlockSize()
	if len(iv) < blockSize {
		return nil, ErrIVLength
	}
	if len(cipherText) == 0 || len(cipherText)%blockSize != 0 {
		return nil, ErrCipherText
	}
	iv = iv[:blockSize]

	var dst = make([]byte, len(cipherText))

	var mode = cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(dst, cipherText)
	return pkcs7UnPadding(dst)
}

// CFB模式
func AesCfbEncrypt(plaintext, key, iv []byte) ([]byte, error) {
	var block, err = aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	var blockSize = block.BlockSize()
	if len(iv) < blockSize {
		return nil, ErrIVLength
	}
	iv = iv[:blockSize]

	var dst = make([]byte, len(plaintext))

	var mode = cipher.NewCFBEncrypter(block, iv)
	mode.XORKeyStream(dst, plaintext)
	return dst, nil
}

func AesCfbDecrypt(cipherText, key, iv []byte) ([]byte, error) {
	var block, err = aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	var blockSize = block.BlockSize()
	if len(iv) < blockSize {
		return nil, ErrIVLength
	}
	iv = iv[:blockSize]

	var dst = make([]byte, len(cipherText))

	var mode = cipher.NewCFBDecrypter(block, iv)
	mode.XORKeyStream(dst, cipherText)
	return dst, nil
}

func PKCS7Padding(text []byte, blockSize int) []byte {
	if blockSize <= 0 {
		return text
	}
	var diff = blockSize - len(text)%blockSize
	var paddingText = bytes.Repeat([]byte{byte(diff)}, diff)
	return append(text, paddingText...)
}

// PKCS7UnPadding 去除 PKCS7 填充，填充不合法时返回错误
func PKCS7UnPadding(text []byte) ([]byte, error) {
	return pkcs7UnPadding(text)
}

func pkcs7UnPadding(text []byte) ([]byte, error) {
	var length = len(text)
	if length == 0 {
		return nil, ErrPadding
	}
	var unPadding = int(text[length-1])
	if unPadding == 0 || unPadding > length {
		return nil, ErrPadding
	}
	for _, b := range text[length-unPadding:] {
		if int(b) != unPadding {
			return nil, ErrPadding
		}
	}
	return text[:(length - unPadding)], nil
}
