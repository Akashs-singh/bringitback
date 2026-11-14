package auth

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/bringitback/backend/internal/middleware"
)

type Handler struct {
	service *Service
	issuer  *TokenIssuer
	cookies CookieSettings
}

func NewHandler(service *Service, issuer *TokenIssuer, cookies CookieSettings) *Handler {
	return &Handler{service: service, issuer: issuer, cookies: cookies}
}

func (h *Handler) Signup(c *gin.Context) {
	var req SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please check the details you entered."})
		return
	}

	user, err := h.service.Signup(req)
	if err != nil {
		if errors.Is(err, ErrEmailTaken) || errors.Is(err, ErrPhoneTaken) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong. Please try again."})
		return
	}

	if !h.issueSession(c, user.ID) {
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": toUserResponse(user)})
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please check the details you entered."})
		return
	}

	user, err := h.service.Login(req)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong. Please try again."})
		return
	}

	if !h.issueSession(c, user.ID) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": toUserResponse(user)})
}

func (h *Handler) Logout(c *gin.Context) {
	ClearSessionCookie(c, h.cookies)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) Me(c *gin.Context) {
	userID, ok := middleware.UserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not logged in."})
		return
	}

	user, err := h.service.GetByID(userID.String())
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not logged in."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": toUserResponse(user)})
}

// issueSession writes the session cookie for userID. Returns false (and
// has already written an error response) if issuing the token failed.
func (h *Handler) issueSession(c *gin.Context, userID uuid.UUID) bool {
	token, expiresAt, err := h.issuer.Issue(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong. Please try again."})
		return false
	}
	SetSessionCookie(c, h.cookies, token, expiresAt)
	return true
}
