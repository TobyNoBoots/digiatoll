package account

import (
	"crypto/rand"
	"crypto/subtle"
	"digiatoll/backend/database"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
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

	// --------------------- JWT config
	var tokenExpirationTime = 24 * time.Hour
	var jwtSecret = []byte(os.Getenv("JWT_SECRET"))
	var devModeString string = os.Getenv("DEV_MODE")
	var domainString string = os.Getenv("DOMAIN")
	var secureBool bool = true

	if devModeString == "true" {
		secureBool = true
	}

	// make sure the request is correct
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid sign in request"})
		return
	}

	// grab the salt and hash for the provided username
	storedhash, storedsalt, userId, nickname, err := database.FetchUserLogin(request.Username)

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
		Username: nickname,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userId,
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

	c.SetCookieData(&http.Cookie{
		Name:     "user",
		Value:    tokenString,
		Path:     "/",
		Domain:   domainString,
		Expires:  time.Now().Add(1 * time.Hour),
		MaxAge:   3600,
		Secure:   secureBool,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	c.JSON(http.StatusOK, gin.H{"message": "signed in"})
}

func SignOut(c *gin.Context) {

	// clear out the user cookie
	// setting its TTL to -1 deletes it
	c.SetCookie(
		"user",
		"",
		-1,
		"/",
		"",
		true,
		true,
	)

	c.JSON(http.StatusOK, gin.H{"message": "signed out!"})
}

func GetInventory(c *gin.Context) {
	// get the userid from the headers
	userId := c.GetString("userId")
	inventory, err := database.FetchInventory(userId)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, inventory)

}

func Exp(c *gin.Context) {
	// get the userid from the headers
	userId := c.GetString("userId")
	lvl, exp, err := database.GetUserLvl(userId)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"lvl": lvl, "exp": exp})
}

// return the users information
func WhoAmI(c *gin.Context) {
	username := c.GetString("username")

	c.JSON(http.StatusOK, gin.H{"user": username})
}
