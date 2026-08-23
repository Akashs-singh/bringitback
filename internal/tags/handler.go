package tags

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/bringitback/backend/internal/middleware"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// ---------------------------------------------------------------------------
// Public (no auth) — rate limited at the route level, see routes package.
// ---------------------------------------------------------------------------

func (h *Handler) GetPublicTag(c *gin.Context) {
	tag, err := h.service.GetPublicTag(c.Param("tag_id"))
	if err != nil {
		h.respondTagError(c, err)
		return
	}
	c.JSON(http.StatusOK, tag)
}

func (h *Handler) RecordScan(c *gin.Context) {
	err := h.service.RecordScan(c.Param("tag_id"), c.GetHeader("User-Agent"))
	if err != nil {
		h.respondTagError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) Contact(c *gin.Context) {
	var req ContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please check the details you entered."})
		return
	}
	if req.Method == "anonymous_message" && req.Message == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please include a message."})
		return
	}

	err := h.service.Contact(c.Param("tag_id"), req)
	if err != nil {
		if errors.Is(err, ErrContactNotAllowed) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		h.respondTagError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) FoundReport(c *gin.Context) {
	var req FoundReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please check the details you entered."})
		return
	}

	err := h.service.FoundReport(c.Param("tag_id"), req)
	if err != nil {
		h.respondTagError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ---------------------------------------------------------------------------
// Owner-facing (authenticated)
// ---------------------------------------------------------------------------

func (h *Handler) RegisterTag(c *gin.Context) {
	ownerID, ok := middleware.UserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Please log in to continue."})
		return
	}

	var req RegisterTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please check the details you entered."})
		return
	}

	tag, err := h.service.RegisterTag(c.Param("tag_id"), ownerID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrTagAlreadyClaimed):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		case errors.Is(err, ErrInvalidCategory):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong. Please try again."})
		}
		return
	}
	c.JSON(http.StatusCreated, tag)
}

func (h *Handler) ListMyTags(c *gin.Context) {
	ownerID, _ := middleware.UserIDFromContext(c)
	tagList, err := h.service.ListMyTags(ownerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong. Please try again."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"tags": tagList})
}

func (h *Handler) GetMyTag(c *gin.Context) {
	ownerID, _ := middleware.UserIDFromContext(c)
	tag, err := h.service.GetMyTag(c.Param("tag_id"), ownerID)
	if err != nil {
		h.respondTagError(c, err)
		return
	}
	c.JSON(http.StatusOK, tag)
}

func (h *Handler) UpdateMyTag(c *gin.Context) {
	ownerID, _ := middleware.UserIDFromContext(c)

	var req UpdateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please check the details you entered."})
		return
	}

	tag, err := h.service.UpdateMyTag(c.Param("tag_id"), ownerID, req)
	if err != nil {
		h.respondTagError(c, err)
		return
	}
	c.JSON(http.StatusOK, tag)
}

func (h *Handler) DeleteMyTag(c *gin.Context) {
	ownerID, _ := middleware.UserIDFromContext(c)
	if err := h.service.DisableTag(c.Param("tag_id"), ownerID); err != nil {
		h.respondTagError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) SetLost(c *gin.Context) {
	ownerID, _ := middleware.UserIDFromContext(c)
	tag, err := h.service.SetLostMode(c.Param("tag_id"), ownerID, true)
	if err != nil {
		h.respondTagError(c, err)
		return
	}
	c.JSON(http.StatusOK, tag)
}

func (h *Handler) SetFound(c *gin.Context) {
	ownerID, _ := middleware.UserIDFromContext(c)
	tag, err := h.service.SetLostMode(c.Param("tag_id"), ownerID, false)
	if err != nil {
		h.respondTagError(c, err)
		return
	}
	c.JSON(http.StatusOK, tag)
}

func (h *Handler) EnableMyTag(c *gin.Context) {
	ownerID, _ := middleware.UserIDFromContext(c)
	tag, err := h.service.EnableTag(c.Param("tag_id"), ownerID)
	if err != nil {
		h.respondTagError(c, err)
		return
	}
	c.JSON(http.StatusOK, tag)
}

func (h *Handler) ListScanEvents(c *gin.Context) {
	ownerID, _ := middleware.UserIDFromContext(c)
	events, err := h.service.ListScanEvents(c.Param("tag_id"), ownerID)
	if err != nil {
		h.respondTagError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"events": events})
}

// NewTagID mints a fresh, unclaimed tag ID. Intended for an internal/admin
// tool that prints physical tags in batches — not exposed to the public
// frontend today, but routed and authenticated the same way as any other
// owner action so it's easy to gate behind an admin role later.
func (h *Handler) NewTagID(c *gin.Context) {
	id, err := h.service.NewTagID()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong. Please try again."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"tagId": id})
}

func (h *Handler) respondTagError(c *gin.Context, err error) {
	if errors.Is(err, ErrTagNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tag not found."})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong. Please try again."})
}
