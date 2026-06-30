package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
)

const (
	iterations = 120_000
	keyLength  = 32
)

func HashPassword(password string) (string, error) {
	var salt [16]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return "", err
	}
	key := pbkdf2Key([]byte(password), salt[:], iterations, keyLength)
	return fmt.Sprintf("pbkdf2$%d$%s$%s",
		iterations,
		base64.RawStdEncoding.EncodeToString(salt[:]),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

func VerifyPassword(hash string, password string) bool {
	parts := strings.Split(hash, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2" {
		return false
	}
	var gotIterations int
	if _, err := fmt.Sscanf(parts[1], "%d", &gotIterations); err != nil {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return false
	}
	got := pbkdf2Key([]byte(password), salt, gotIterations, len(want))
	return subtle.ConstantTimeCompare(got, want) == 1
}

func pbkdf2Key(password, salt []byte, iter, keyLen int) []byte {
	hashLen := sha256.Size
	numBlocks := (keyLen + hashLen - 1) / hashLen
	key := make([]byte, 0, numBlocks*hashLen)
	for block := 1; block <= numBlocks; block++ {
		key = append(key, pbkdf2Block(password, salt, iter, block)...)
	}
	return key[:keyLen]
}

func pbkdf2Block(password, salt []byte, iter, block int) []byte {
	input := make([]byte, 0, len(salt)+4)
	input = append(input, salt...)
	input = append(input, byte(block>>24), byte(block>>16), byte(block>>8), byte(block))
	u := hmacSHA256(password, input)
	out := append([]byte(nil), u...)
	for i := 1; i < iter; i++ {
		u = hmacSHA256(password, u)
		for j := range out {
			out[j] ^= u[j]
		}
	}
	return out
}

func hmacSHA256(key, message []byte) []byte {
	blockSize := 64
	if len(key) > blockSize {
		sum := sha256.Sum256(key)
		key = sum[:]
	}
	padded := make([]byte, blockSize)
	copy(padded, key)
	outer := make([]byte, blockSize)
	inner := make([]byte, blockSize)
	for i := 0; i < blockSize; i++ {
		outer[i] = padded[i] ^ 0x5c
		inner[i] = padded[i] ^ 0x36
	}
	innerHash := sha256.New()
	innerHash.Write(inner)
	innerHash.Write(message)
	innerSum := innerHash.Sum(nil)

	outerHash := sha256.New()
	outerHash.Write(outer)
	outerHash.Write(innerSum)
	return outerHash.Sum(nil)
}
