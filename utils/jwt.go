package utils

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var gJwtSecret = []byte(os.Getenv("JWT_SECRET"))

func init() {
	if len(gJwtSecret) == 0 {
		gJwtSecret = []byte("mathew_garments_super_secret_key") // Default secret
	}
}

func GenerateJWT(pUserId uint) (string, error) {
	// Session duration 12 hours
	lExpirationTime := time.Now().Add(12 * time.Hour)
	lClaims := &jwt.RegisteredClaims{
		Subject:   fmt.Sprint(pUserId),
		ExpiresAt: jwt.NewNumericDate(lExpirationTime),
	}

	lToken := jwt.NewWithClaims(jwt.SigningMethodHS256, lClaims)
	return lToken.SignedString(gJwtSecret)
}

func ValidateToken(pTokenString string) (*jwt.Token, error) {
	return jwt.Parse(pTokenString, func(pToken *jwt.Token) (interface{}, error) {
		return gJwtSecret, nil
	})
}

// GetUserID Extracts the userID safely from the http request context
func GetUserID(pR *http.Request) (uint, error) {
	lUserId := pR.Context().Value("userId")
	if lUserId == nil {
		return 0, fmt.Errorf("user ID not found in context")
	}
	
	// JWT subject claim is parsed as string generically
	lStr, lOk := lUserId.(string)
	if !lOk {
		return 0, fmt.Errorf("user ID format invalid")
	}

	var lId int
	fmt.Sscanf(lStr, "%d", &lId) // A simple conversion, handles implicit type safety
	return uint(lId), nil
}
