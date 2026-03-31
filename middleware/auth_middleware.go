package middleware

import (
	"context"
	"net/http"
	"strings"

	"mathew_garments_backend/utils"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(pNext http.Handler) http.Handler {
	return http.HandlerFunc(func(pW http.ResponseWriter, pR *http.Request) {
		lAuthHeader := pR.Header.Get("Authorization")
		if lAuthHeader == "" {
			http.Error(pW, "Missing authorization header", http.StatusUnauthorized)
			return
		}

		lParts := strings.Split(lAuthHeader, " ")
		if len(lParts) != 2 || lParts[0] != "Bearer" {
			http.Error(pW, "Invalid authorization header format", http.StatusUnauthorized)
			return
		}

		lTokenString := lParts[1]
		lToken, lErr := utils.ValidateToken(lTokenString)

		if lErr != nil || !lToken.Valid {
			http.Error(pW, "Invalid token", http.StatusUnauthorized)
			return
		}

		lClaims, lOk := lToken.Claims.(jwt.MapClaims)
		if !lOk {
			http.Error(pW, "Invalid token claims", http.StatusUnauthorized)
			return
		}

		lUserId := lClaims["sub"]
		lCtx := context.WithValue(pR.Context(), "userId", lUserId)
		pNext.ServeHTTP(pW, pR.WithContext(lCtx))
	})
}
