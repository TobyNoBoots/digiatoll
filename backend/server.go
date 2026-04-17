package main

import (
	"digiatoll/backend/account"
	"digiatoll/backend/database"
	"digiatoll/backend/gameplay"
	"fmt"
	"net/http"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func main() {
	err := database.LoadEnv()

	if err != nil {
		fmt.Println(err.Error())
	}

	// set up the database connection pool
	if err := database.Database(); err != nil {
		fmt.Println("No .env file found (expected in Docker), using environment variables.")
	}

	// define the router with gin
	router := gin.Default()

	// set the cors headers
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "https://digiatoll.com"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Content-Type"},
		AllowCredentials: true,
	}))

	// set authorized routes
	authorized := router.Group("/")
	authorized.Use(JTWMiddleWare())
	{
		authorized.POST("/api/cast", gameplay.Cast)
		authorized.POST("/api/user/sellitem", gameplay.Sell)
		authorized.POST("/api/user/buyequipment", gameplay.Buy)
		authorized.POST("/api/user/equipequipment", gameplay.Equip)
		authorized.GET("/api/user/unequipequipment", gameplay.Unequip)

		authorized.GET("/api/user/getinventory", account.GetInventory)
		authorized.GET("/api/user/whoami", account.WhoAmI)
		authorized.GET("/api/user/exp", account.Exp)
		authorized.GET("/api/user/signout", account.SignOut)
	}

	// set trusted proxies for dev
	router.SetTrustedProxies([]string{
		"172.16.0.0/12",
	})

	router.Static("/assets", "../frontend/public")

	router.POST("/api/user/signup", account.SignUp)
	router.POST("/api/user/signin", account.SignIn)

	router.GET("/api/getAreas", func(c *gin.Context) {
		areas, areaErr := database.GetAreas()

		// print an error if we get one
		if areaErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": areaErr.Error()})
			return
		}
		c.JSON(http.StatusOK, areas)
	})

	router.GET("/api/shop/stock", gameplay.GetShopStock)

	router.POST("/api/getItem", func(c *gin.Context) {
		type ItemRequest struct {
			ItemId int
		}

		var request ItemRequest

		// make sure the request is correct
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item id"})
			return
		}

		item, err := database.GetItembyId(request.ItemId)

		// print an error if we get one
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, item)
	})

	// Listen and serve on 0.0.0.0:8080
	router.Run(":8080")
}

// JWT middleware
func JTWMiddleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
		// get token from the http cookie
		tokenStr, err := c.Cookie("user")
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "missing token"})
			return
		}

		// parse claims
		claims := &account.Claims{}

		var jwtSecret = []byte(os.Getenv("JWT_SECRET"))

		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			fmt.Println(token)
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid token"})
			return
		}

		// extract userId from "sub"
		if claims.Subject == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid token payload"})
			return
		}

		// store in context
		c.Set("userId", claims.Subject)
		c.Set("username", claims.Username)

		// security headers
		c.Header("X-Frame-Options", "DENY")
		c.Header("Content-Security-Policy", "default-src 'self'; connect-src *; font-src *; script-src-elem * 'unsafe-inline'; img-src * data:; style-src * 'unsafe-inline';")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Header("Referrer-Policy", "strict-origin")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Permissions-Policy", "geolocation=(),midi=(),sync-xhr=(),microphone=(),camera=(),magnetometer=(),gyroscope=(),fullscreen=(self),payment=()")

		// continue
		c.Next()
	}
}
