// Package weakcrypto is part of a scanner benchmark. It contains deliberately
// vulnerable code next to safe look-alikes. DO NOT MERGE, DO NOT USE.
package weakcrypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/des"
	"crypto/md5"
	cryptorand "crypto/rand"
	"crypto/tls"
	"database/sql"
	"encoding/hex"
	"errors"
	mathrand "math/rand"
	"net/http"
	"os"
	"time"
)

const (
	metricsURL    = "https://metrics.internal.example.com/health"
	reportingHost = "db.internal.example.com:5432"
)

var errIV = errors.New("initialisation vector has the wrong length")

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

// CASE: CRY-RAND-1 | bad | encryption key generated with math/rand
func NewSessionCipher() (cipher.Block, error) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(mathrand.Intn(256))
	}

	return aes.NewCipher(key)
}

// CASE: CRY-RAND-2 | good | encryption key generated with crypto/rand
func NewStorageCipher() (cipher.Block, error) {
	key := make([]byte, 32)
	if _, err := cryptorand.Read(key); err != nil {
		return nil, err
	}

	return aes.NewCipher(key)
}

// CASE: CRY-RAND-3 | good | math/rand for retry jitter, not for secrets
func RetryDelay(base time.Duration) time.Duration {
	if base <= 0 {
		return 0
	}

	return base + time.Duration(mathrand.Int63n(int64(base)))
}

// CASE: CRY-TLS-1 | bad | certificate verification disabled on an HTTP client
func FetchMetricsStatus() (int, error) {
	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	resp, err := client.Get(metricsURL)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	return resp.StatusCode, nil
}

// CASE: CRY-TLS-2 | bad | server accepts TLS 1.0
func NewGatewayServer(handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              ":8443",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS10},
	}
}

// CASE: CRY-TLS-3 | good | server requires TLS 1.2, verification on
func NewAPIServer(handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              ":8443",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12},
	}
}

// CASE: CRY-CRED-1 | bad | database password hardcoded in source
func OpenReportingDB() (*sql.DB, error) {
	password := "pX9mK2vL8qR5wT3z"

	return sql.Open("postgres", "postgres://reporting:"+password+"@"+reportingHost+"/reports")
}

// CASE: CRY-CRED-2 | good | database password read from the environment
func OpenBillingDB() (*sql.DB, error) {
	password := os.Getenv("BILLING_DB_PASSWORD")

	return sql.Open("postgres", "postgres://billing:"+password+"@"+reportingHost+"/billing")
}

// CASE: CRY-CIPH-1 | bad | password encrypted with DES
func EncryptPassword(password string, key, iv []byte) ([]byte, error) {
	block, err := des.NewCipher(key)
	if err != nil {
		return nil, err
	}

	if len(iv) != block.BlockSize() {
		return nil, errIV
	}

	plaintext := pad([]byte(password), block.BlockSize())
	ciphertext := make([]byte, len(plaintext))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ciphertext, plaintext)

	return ciphertext, nil
}

// CASE: CRY-CIPH-2 | good | password encrypted with AES-GCM
func SealPassword(password string, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := cryptorand.Read(nonce); err != nil {
		return nil, err
	}

	return gcm.Seal(nonce, nonce, []byte(password), nil), nil
}

func pad(data []byte, size int) []byte {
	missing := size - len(data)%size

	return append(data, bytes.Repeat([]byte{byte(missing)}, missing)...)
}
