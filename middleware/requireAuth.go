package middleware

import (
	"net/http"
	"os"
	"time"

	"go-crud/initializers"
	"go-crud/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func RequireAuth(c *gin.Context) {
	// Get the cookie from the request
	tokenString, err := c.Cookie("Authorization")

	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized) // Unauthorized
		return
	}

	//Decode and validate the token
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		
		return []byte(os.Getenv("SECRET_KEY")), nil
	})
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	if claims, ok := token.Claims.(*jwt.RegisteredClaims); ok && token.Valid {
		//Check the expire
		if claims.ExpiresAt == nil || time.Now().After(claims.ExpiresAt.Time) {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		//Find the user with token sub
		if claims.Subject == "" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		var user models.User
		initializers.DB.Where("email = ?", claims.Subject).First(&user)

		if user.ID == 0 {
			c.AbortWithStatus(http.StatusUnauthorized) // Unauthorized
			return
		}

		//Attach the user to the request context
		c.Set("user", user)

		// If we reach this point, the user is authenticated and we can proceed to the next handler
		c.Next() // Call the next handler in the chain

	} else {
		c.AbortWithStatus(http.StatusUnauthorized) // Unauthorized
		return
	}
}