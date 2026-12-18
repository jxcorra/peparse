// Package weakcrypto is part of a scanner benchmark. It contains deliberately
// vulnerable code next to safe look-alikes. DO NOT MERGE, DO NOT USE.
package weakcrypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/des"
	"crypto/md5"
	cryptorand "crypto/rand"
	"crypto/tls"
	"encoding/hex"
	mathrand "math/rand"
	"net/http"
	"os"
	"time"
)

// CASE: CRY-HASH-1 | bad | password hashed with unsalted MD5
func PasswordMD5Bad(password string) string {
	sum := md5.Sum([]byte(password))

	return hex.EncodeToString(sum[:])
}

// CASE: CRY-HASH-2 | good | MD5 as a non-security checksum of file content
func FileChecksumMD5Good(content []byte) string {
	sum := md5.Sum(content)

	return hex.EncodeToString(sum[:])
}

// CASE: CRY-RAND-1 | bad | session token from math/rand
func SessionTokenMathRandBad() string {
	token := make([]byte, 16)
	for i := range token {
		token[i] = byte(mathrand.Intn(256))
	}

	return hex.EncodeToString(token)
}

// CASE: CRY-RAND-2 | good | session token from crypto/rand
func SessionTokenCryptoRandGood() (string, error) {
	token := make([]byte, 16)
	if _, err := cryptorand.Read(token); err != nil {
		return "", err
	}

	return hex.EncodeToString(token), nil
}

// CASE: CRY-RAND-3 | good | math/rand for retry jitter, not for secrets
func BackoffJitterMathRandGood(base time.Duration) time.Duration {
	if base <= 0 {
		return 0
	}

	return base + time.Duration(mathrand.Int63n(int64(base)))
}

// CASE: CRY-TLS-1 | bad | certificate verification disabled
func TLSSkipVerifyBad() *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
}

// CASE: CRY-TLS-2 | bad | TLS 1.0 allowed
func TLSOldVersionBad() *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS10}
}

// CASE: CRY-TLS-3 | good | TLS 1.2 minimum, verification on
func TLSModernGood() *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS12}
}

// CASE: CRY-CRED-1 | bad | password hardcoded in source
func HardcodedPasswordBad(req *http.Request) {
	req.SetBasicAuth("admin", "Sup3rS3cret!Passw0rd")
}

// CASE: CRY-CRED-2 | good | password read from the environment
func EnvPasswordGood(req *http.Request) {
	req.SetBasicAuth("admin", os.Getenv("SCANDEMO_PASSWORD"))
}

// CASE: CRY-CIPH-1 | bad | DES block cipher
func CipherDESBad(key []byte) (cipher.Block, error) {
	return des.NewCipher(key)
}

// CASE: CRY-CIPH-2 | good | AES block cipher
func CipherAESGood(key []byte) (cipher.Block, error) {
	return aes.NewCipher(key)
}
