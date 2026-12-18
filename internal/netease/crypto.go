package netease

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
)

const (
	weapiPresetKey = "0CoJUm6Qyw8W8jud"
	weapiIV        = "0102030405060708"
	weapiPubExp    = "010001"
	weapiModulus   = "00e0b509f6259df8642dbc35662901477df22677ec152b5ff68ace615bb7b725" +
		"152b3ab17a876aea8a5aa76d2e417629ec4ee341f56135fccf695280104e0312" +
		"ecbda92557c93870114af6c9d05c4f7f0c3685b7a46bee255932575cce10b424" +
		"d813cfe4875d3e82047b97ddef52741d546b8e289dc6935b3ece0462db0a22b8e7"
	weapiAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

var (
	rsaModulus  *big.Int
	rsaExponent *big.Int
)

func init() {
	rsaModulus, _ = new(big.Int).SetString(weapiModulus, 16)
	rsaExponent, _ = new(big.Int).SetString(weapiPubExp, 16)
}

// EncryptWEAPI encrypts a JSON-serializable payload into NetEase WEAPI
// form parameters ("params" and "encSecKey").
func EncryptWEAPI(payload any) (params, encSecKey string, err error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", "", err
	}
	secretKey, err := randomKey(16)
	if err != nil {
		return "", "", err
	}
	return encryptWEAPIWithKey(raw, secretKey)
}

func encryptWEAPIWithKey(raw, secretKey []byte) (params, encSecKey string, err error) {
	first, err := aesCBCEncrypt(raw, []byte(weapiPresetKey), []byte(weapiIV))
	if err != nil {
		return "", "", err
	}
	firstB64 := base64.StdEncoding.EncodeToString(first)
	second, err := aesCBCEncrypt([]byte(firstB64), secretKey, []byte(weapiIV))
	if err != nil {
		return "", "", err
	}
	params = base64.StdEncoding.EncodeToString(second)

	rev := make([]byte, len(secretKey))
	for i := range secretKey {
		rev[len(secretKey)-1-i] = secretKey[i]
	}
	encSecKey = rsaEncryptNoPadding(rev)
	return params, encSecKey, nil
}

func randomKey(n int) ([]byte, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	for i, b := range buf {
		buf[i] = weapiAlphabet[int(b)%len(weapiAlphabet)]
	}
	return buf, nil
}

func aesCBCEncrypt(plain, key, iv []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if len(iv) != block.BlockSize() {
		return nil, errors.New("invalid aes iv length")
	}
	padLen := block.BlockSize() - len(plain)%block.BlockSize()
	padded := make([]byte, len(plain)+padLen)
	copy(padded, plain)
	copy(padded[len(plain):], bytes.Repeat([]byte{byte(padLen)}, padLen))

	out := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, padded)
	return out, nil
}

func rsaEncryptNoPadding(plain []byte) string {
	m := new(big.Int).SetBytes(plain)
	c := new(big.Int).Exp(m, rsaExponent, rsaModulus)
	raw := c.Bytes()
	out := make([]byte, 128)
	if len(raw) >= len(out) {
		copy(out, raw[len(raw)-len(out):])
	} else {
		copy(out[len(out)-len(raw):], raw)
	}
	return hex.EncodeToString(out)
}
