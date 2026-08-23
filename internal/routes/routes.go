package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/bringitback/backend/internal/auth"
	"github.com/bringitback/backend/internal/middleware"
	"github.com/bringitback/backend/internal/tags"
)

type Dependencies struct {
	AuthHandler    *auth.Handler
	TagsHandler    *tags.Handler
	TokenVerifier  middleware.TokenVerifier
	AllowedOrigins []string

	// PublicLimiter guards cheap-to-abuse, unauthenticated endpoints (tag
	// lookups, scans, contact/found-report submissions, login attempts).
	PublicLimiter *middleware.RateLimiter
}

func New(deps Dependencies) *gin.Engine {
	r := gin.New()
	r.Use(middleware.Recovery())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(deps.AllowedOrigins))

	// Trust only the immediate proxy for X-Forwarded-For when determining
	// client IP for rate limiting — avoids spoofed headers bypassing limits.
	_ = r.SetTrustedProxies(nil)

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	requireAuth := middleware.RequireAuth(deps.TokenVerifier)
	limited := deps.PublicLimiter.Limit()

	registerAuthRoutes(api, deps.AuthHandler, requireAuth, limited)
	registerTagRoutes(api, deps.TagsHandler, requireAuth, limited)

	return r
}

func registerAuthRoutes(api *gin.RouterGroup, h *auth.Handler, requireAuth, limited gin.HandlerFunc) {
	authGroup := api.Group("/auth")
	// Rate limited: signup/login are the classic brute-force / credential
	// stuffing targets.
	authGroup.POST("/signup", limited, h.Signup)
	authGroup.POST("/login", limited, h.Login)
	authGroup.POST("/logout", h.Logout)
	authGroup.GET("/me", requireAuth, h.Me)
}

func registerTagRoutes(api *gin.RouterGroup, h *tags.Handler, requireAuth, limited gin.HandlerFunc) {
	// Public, finder-facing routes. Every one of these is safe to call
	// without an account and is rate limited per IP.
	publicTags := api.Group("/tags")
	publicTags.GET("/:tag_id", limited, h.GetPublicTag)
	publicTags.POST("/:tag_id/scan", limited, h.RecordScan)
	publicTags.POST("/:tag_id/contact", limited, h.Contact)
	publicTags.POST("/:tag_id/found-report", limited, h.FoundReport)
	// Registration requires an authenticated owner but is still keyed off
	// the public tag ID, per the product's route design.
	publicTags.POST("/:tag_id/register", requireAuth, h.RegisterTag)

	// Owner-facing dashboard routes — every handler re-checks ownership of
	// :tag_id against the authenticated user before reading or writing
	// anything (see tags.Service.findOwnedTag).
	myTags := api.Group("/my/tags")
	myTags.Use(requireAuth)
	myTags.GET("", h.ListMyTags)
	myTags.GET("/:tag_id", h.GetMyTag)
	myTags.PUT("/:tag_id", h.UpdateMyTag)
	myTags.DELETE("/:tag_id", h.DeleteMyTag)
	myTags.POST("/:tag_id/lost", h.SetLost)
	myTags.POST("/:tag_id/found", h.SetFound)
	myTags.POST("/:tag_id/enable", h.EnableMyTag)
	myTags.GET("/:tag_id/scans", h.ListScanEvents)

	// Internal tooling: mint a fresh unclaimed tag ID for a batch of
	// physical tags. Authenticated today; gate behind an admin role before
	// exposing this beyond internal use.
	api.POST("/admin/tags/new-id", requireAuth, h.NewTagID)
}
