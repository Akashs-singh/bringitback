package auth

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// SessionCookieName must stay in sync with middleware.SessionCookieName.
// It's duplicated (rather than imported) because middleware.RequireAuth
// needs to read this cookie, and auth already imports middleware for
// UserIDFromContext — importing it back the other way would be a cycle.
const SessionCookieName = "bib_session"

type CookieSettings struct {
	Secure bool
	Domain string
}

// SetSessionCookie writes the session JWT as an httpOnly cookie so it's
// inaccessible to frontend JavaScript (mitigating XSS token theft). SameSite
// is set to Lax, which still allows the cookie on top-level navigations
// (e.g. following a QR code link) while blocking most CSRF vectors.
func SetSessionCookie(c *gin.Context, settings CookieSettings, token string, expiresAt time.Time) {
	maxAge := int(time.Until(expiresAt).Seconds())
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookieName, token, maxAge, "/", settings.Domain, settings.Secure, true)
}

func ClearSessionCookie(c *gin.Context, settings CookieSettings) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookieName, "", -1, "/", settings.Domain, settings.Secure, true)
}
