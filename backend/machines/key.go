package machines

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

const keyPrefix = "vgl_"

// newKey returns a key to hand to the agent once, and what to store about it.
func newKey() (key, hash, prefix string, err error) {
	secret := make([]byte, 32)
	if _, err = rand.Read(secret); err != nil {
		return "", "", "", err
	}
	key = keyPrefix + hex.EncodeToString(secret)

	return key, hashKey(key), key[:len(keyPrefix)+4], nil
}

// hashKey is SHA-256: the key is long and random, so the database can look it up by its hash.
func hashKey(key string) string {
	sum := sha256.Sum256([]byte(key))

	return hex.EncodeToString(sum[:])
}
