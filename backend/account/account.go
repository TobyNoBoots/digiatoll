package account

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"

	"golang.org/x/crypto/argon2"
)

// set the parameters for the hash
const (
	argonTime    uint32 = 2         // number of iterations
	argonMemory  uint32 = 19 * 1024 // 64 MB
	argonThreads uint8  = 4
	argonKeyLen  uint32 = 32
	saltLen             = 16
)

// generate a salt
func generateSalt() []byte {
	// make the salt slice
	salt := make([]byte, 16)

	// fill our salt slice with random bytes
	rand.Read(salt)
	return salt
}

// hash a password
func HashPassword(plainTextPassword string) (string, string) {
	salt := generateSalt()

	// generate the hash
	hash := argon2.IDKey([]byte(plainTextPassword), salt, argonTime, argonMemory, argonThreads, argonKeyLen)

	// encode the generated hash and salt with base64
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	return b64Salt, b64Hash
}

// check the hashed password against the original plain text password
func CheckPassword(plainTextPassword string, b64salt string, b64hash string) (bool, error) {
	salt, _ := base64.RawStdEncoding.DecodeString(b64salt)
	expectedHash, _ := base64.RawStdEncoding.DecodeString(b64hash)

	calculated := argon2.IDKey([]byte(plainTextPassword), salt, argonTime, argonMemory, argonThreads, uint32(len(expectedHash)))

	return subtle.ConstantTimeCompare(calculated, expectedHash) == 1, nil
}
