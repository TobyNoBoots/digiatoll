package account

import (
	"crypto/rand"
	"crypto/subtle"
	"digiatoll/backend/database"
	"encoding/base64"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/argon2"
)

// -------------------------------- password salting and hashing logic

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

// --------------------------------- routes
// the sign up request
type AccountRequest struct {
	Username string
	Password string
}

// create a user account
func SignUp(c *gin.Context) {
	var request AccountRequest

	// make sure the request is correct
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid sign up request"})
		return
	}

	// hash and encode the passwords
	salt64, hashpass64 := HashPassword(request.Password)

	uuid, err := database.CreateUser(request.Username, hashpass64, salt64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User created successfully", "uuid": uuid})

}

// create a user account
func SignIn(c *gin.Context) {
	var request AccountRequest

	// make sure the request is correct
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid sign in request"})
		return
	}

	// grab the salt and hash for the provided username
	storedhash, storedsalt, err := database.FetchUserLogin(request.Username)

	// check for error in database return
	if err != nil {
		c.JSON(http.StatusBadRequest, "Database Error")
		return
	}

	// compare the stored salt and hash against the provided plaintext password
	authenticated, passwordErr := CheckPassword(request.Password, storedsalt, storedhash)

	if passwordErr != nil || authenticated == false {
		c.JSON(http.StatusBadRequest, "Invalid username or password combination")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Authenticated!"})

}
