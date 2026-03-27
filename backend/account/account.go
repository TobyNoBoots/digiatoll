package account

import (
	"crypto/rand"
	"crypto/subtle"
	"digiatoll/backend/database"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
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

// --------------------- JWT config
// load the env
func LoadEnv() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}
}

var tokenExpirationTime = 24 * time.Hour
var jwtSecret = []byte(os.Getenv("JWT_SECRET"))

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
	// return error if given empty values
	if plainTextPassword == "" {
		return false, fmt.Errorf("password cannot be empty")
	}
	if b64salt == "" {
		return false, fmt.Errorf("salt is missing (user may not exist)")
	}
	if b64hash == "" {
		return false, fmt.Errorf("stored hash is missing (user may not exist)")
	}

	salt, _ := base64.RawStdEncoding.DecodeString(b64salt)

	expectedHash, _ := base64.RawStdEncoding.DecodeString(b64hash)

	calculated := argon2.IDKey([]byte(plainTextPassword), salt, argonTime, argonMemory, argonThreads, uint32(len(expectedHash)))

	return subtle.ConstantTimeCompare(calculated, expectedHash) == 1, nil
}

// --------------------------------- routes
// --------------------- request structs
type AccountRequest struct {
	Username string
	Password string
}

type GetInventoryRequest struct {
	Uuid string
}

type SetInventoryRequest struct {
	Uuid   string
	ItemId string
}

type TokenResponse struct {
	Token     string
	ExpiresAt int64
}

type Claims struct {
	UserID   string
	Username string
	jwt.RegisteredClaims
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
	storedhash, storedsalt, userId, err := database.FetchUserLogin(request.Username)

	// check for error in database return
	if err != nil {
		c.JSON(http.StatusBadRequest, "Database Error")
		return
	}

	// compare the stored salt and hash against the provided plaintext password
	authenticated, passwordErr := CheckPassword(request.Password, storedsalt, storedhash)

	// give error if authentication check errors out
	if passwordErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Authentication error"})
		return
	}

	// give error if authentication fails
	if !authenticated {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Authentication error"})
		return
	}

	// JWT claim
	claims := Claims{
		UserID:   userId,
		Username: request.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenExpirationTime)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "digiatoll",
		},
	}

	// JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// TODO make the server store this as a cookie
	c.JSON(http.StatusOK, gin.H{
		"message": "Authenticated!",
		"token":   tokenString,
		"userId":  userId,
	})

}

func GetInventory(c *gin.Context) {
	var request GetInventoryRequest

	// make sure the request is correct
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	inventory, err := database.FetchInventory(request.Uuid)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, inventory)

}

func SetInventory(c *gin.Context) {
	var request SetInventoryRequest

	// make sure the request is correct
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	err := database.AddItemToInventory(request.Uuid, request.ItemId)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, "Item added to inventory")

}
