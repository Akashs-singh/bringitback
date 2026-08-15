package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const userIDContextKey = "userID"

// TokenVerifier is the minimal interface middleware needs from
// auth.TokenIssuer, so this package never has to import the auth package
// (which would create an import cycle, since auth imports middleware for
// UserIDFromContext).
type TokenVerifier interface {
	Verify(token string) (uuid.UUID, error)
}

const SessionCookieName = "bib_session"

// RequireAuth rejects the request with 401 unless a valid session cookie
// is present. Use on every /api/my/* route.
func RequireAuth(verifier TokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := verifyRequest(c, verifier)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Please log in to continue."})
			return
		}
		c.Set(userIDContextKey, userID)
		c.Next()
	}
}

// OptionalAuth attaches the user ID to the context if a valid session is
// present, but never blocks the request. Useful for endpoints that behave
// slightly differently for logged-in users without requiring login.
func OptionalAuth(verifier TokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		if userID, ok := verifyRequest(c, verifier); ok {
			c.Set(userIDContextKey, userID)
		}
		c.Next()
	}
}

func verifyRequest(c *gin.Context, verifier TokenVerifier) (uuid.UUID, bool) {
	cookie, err := c.Cookie(SessionCookieName)
	if err != nil || cookie == "" {
		return uuid.Nil, false
	}
	userID, err := verifier.Verify(cookie)
	if err != nil {
		return uuid.Nil, false
	}
	return userID, true
}

// UserIDFromContext reads the authenticated user's ID set by RequireAuth
// or OptionalAuth. Handlers should always check the bool.
func UserIDFromContext(c *gin.Context) (uuid.UUID, bool) {
	v, exists := c.Get(userIDContextKey)
	if !exists {
		return uuid.Nil, false
	}
	id, ok := v.(uuid.UUID)
	return id, ok
}
