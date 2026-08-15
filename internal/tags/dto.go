package tags

import (
	"strings"
	"time"

	"github.com/bringitback/backend/internal/models"
)

// ---------------------------------------------------------------------------
// Requests
// ---------------------------------------------------------------------------

type RegisterTagRequest struct {
	Category     models.TagCategory `json:"category" binding:"required"`
	DisplayName  string             `json:"displayName" binding:"required,min=1,max=120"`
	Description  string             `json:"description" binding:"max=2000"`
	Metadata     map[string]string  `json:"metadata"`
	Privacy      *PrivacyInput      `json:"privacy"`
	ContactPhone string             `json:"contactPhone" binding:"max=32"`
	ContactEmail string             `json:"contactEmail" binding:"omitempty,email"`
}

type UpdateTagRequest struct {
	DisplayName  string            `json:"displayName" binding:"required,min=1,max=120"`
	Description  string            `json:"description" binding:"max=2000"`
	Metadata     map[string]string `json:"metadata"`
	Privacy      PrivacyInput      `json:"privacy"`
	ContactPhone string            `json:"contactPhone" binding:"max=32"`
	ContactEmail string            `json:"contactEmail" binding:"omitempty,email"`
}

type PrivacyInput struct {
	ShowFirstName          bool `json:"showFirstName"`
	ShowDescription        bool `json:"showDescription"`
	AllowCalls             bool `json:"allowCalls"`
	AllowWhatsApp          bool `json:"allowWhatsApp"`
	AllowAnonymousMessages bool `json:"allowAnonymousMessages"`
	ShowPhone              bool `json:"showPhone"`
	ShowEmail              bool `json:"showEmail"`
}

func (p PrivacyInput) toModel() models.PrivacySettings {
	return models.PrivacySettings(p)
}

type ContactRequest struct {
	Method  models.ContactMethod `json:"method" binding:"required,oneof=call whatsapp anonymous_message"`
	Message string                `json:"message" binding:"max=2000"`
}

type FoundReportRequest struct {
	Location string `json:"location" binding:"max=255"`
	Note     string `json:"note" binding:"max=2000"`
}

// ---------------------------------------------------------------------------
// Responses
// ---------------------------------------------------------------------------

// PublicTagResponse is exactly what an anonymous finder is allowed to see.
// Every field here has already been filtered through the tag's privacy
// settings — there is no raw owner/user data reachable from this struct.
type PublicTagResponse struct {
	TagID           string      `json:"tagId"`
	Category        string      `json:"category"`
	DisplayName     string      `json:"displayName"`
	Description     string      `json:"description,omitempty"`
	OwnerFirstName  string      `json:"ownerFirstName,omitempty"`
	Status          string      `json:"status"`
	LostMode        bool        `json:"lostMode"`
	ContactOptions  ContactInfo `json:"contactOptions"`
}

type ContactInfo struct {
	AllowCalls             bool   `json:"allowCalls"`
	AllowWhatsApp          bool   `json:"allowWhatsApp"`
	AllowAnonymousMessages bool   `json:"allowAnonymousMessages"`
	Phone                  string `json:"phone,omitempty"`
	Email                  string `json:"email,omitempty"`
}

// OwnerTagResponse is the full, private shape returned only to the tag's
// owner on /api/my/tags routes.
type OwnerTagResponse struct {
	TagID        string            `json:"tagId"`
	Category     string            `json:"category"`
	DisplayName  string            `json:"displayName"`
	Description  string            `json:"description"`
	Status       string            `json:"status"`
	LostMode     bool              `json:"lostMode"`
	Metadata     map[string]string `json:"metadata"`
	Privacy      PrivacyInput      `json:"privacy"`
	ContactPhone string            `json:"contactPhone,omitempty"`
	ContactEmail string            `json:"contactEmail,omitempty"`
	CreatedAt    time.Time         `json:"createdAt"`
	LastScanAt   *time.Time        `json:"lastScanAt"`
}

type ScanEventResponse struct {
	ID                  string    `json:"id"`
	EventType           string    `json:"eventType"`
	ApproximateLocation string    `json:"approximateLocation,omitempty"`
	Note                string    `json:"note,omitempty"`
	CreatedAt           time.Time `json:"createdAt"`
}

func toPublicTagResponse(t *models.Tag) PublicTagResponse {
	privacy := t.Privacy.Data()

	resp := PublicTagResponse{
		TagID:       t.TagID,
		Category:    string(t.Category),
		DisplayName: t.DisplayName,
		Status:      string(t.Status),
		LostMode:    t.LostMode,
		ContactOptions: ContactInfo{
			AllowCalls:             privacy.AllowCalls,
			AllowWhatsApp:          privacy.AllowWhatsApp,
			AllowAnonymousMessages: privacy.AllowAnonymousMessages,
		},
	}

	if privacy.ShowDescription {
		resp.Description = t.Description
	}
	if privacy.ShowFirstName && t.Owner != nil {
		resp.OwnerFirstName = firstName(t.Owner.Name)
	}
	if privacy.ShowPhone && t.ContactPhone != "" {
		resp.ContactOptions.Phone = t.ContactPhone
	}
	if privacy.ShowEmail && t.ContactEmail != "" {
		resp.ContactOptions.Email = t.ContactEmail
	}

	return resp
}

func toOwnerTagResponse(t *models.Tag) OwnerTagResponse {
	privacy := t.Privacy.Data()
	return OwnerTagResponse{
		TagID:        t.TagID,
		Category:     string(t.Category),
		DisplayName:  t.DisplayName,
		Description:  t.Description,
		Status:       string(t.Status),
		LostMode:     t.LostMode,
		Metadata:     t.Metadata.Data(),
		Privacy:      PrivacyInput(privacy),
		ContactPhone: t.ContactPhone,
		ContactEmail: t.ContactEmail,
		CreatedAt:    t.CreatedAt,
		LastScanAt:   t.LastScanAt,
	}
}

func toScanEventResponse(e *models.TagScanEvent) ScanEventResponse {
	return ScanEventResponse{
		ID:                  e.ID.String(),
		EventType:           string(e.EventType),
		ApproximateLocation: e.ApproximateLocation,
		Note:                e.Note,
		CreatedAt:           e.CreatedAt,
	}
}

func firstName(fullName string) string {
	parts := strings.Fields(fullName)
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}
