package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type TagCategory string

const (
	CategoryKeys        TagCategory = "keys"
	CategoryWallet      TagCategory = "wallet"
	CategoryBag         TagCategory = "bag"
	CategoryLuggage     TagCategory = "luggage"
	CategoryPet         TagCategory = "pet"
	CategoryBike        TagCategory = "bike"
	CategoryElectronics TagCategory = "electronics"
	CategoryPersonal    TagCategory = "personal"
	CategoryOther       TagCategory = "other"
)

var ValidCategories = map[TagCategory]bool{
	CategoryKeys: true, CategoryWallet: true, CategoryBag: true,
	CategoryLuggage: true, CategoryPet: true, CategoryBike: true,
	CategoryElectronics: true, CategoryPersonal: true, CategoryOther: true,
}

type TagStatus string

const (
	StatusActive   TagStatus = "active"
	StatusLost     TagStatus = "lost"
	StatusFound    TagStatus = "found"
	StatusDisabled TagStatus = "disabled"
)

// PrivacySettings controls exactly what an anonymous finder can see and do.
// Defaults (set at registration time) are privacy-safe: no phone/email
// exposure, no calls, until the owner explicitly opts in.
type PrivacySettings struct {
	ShowFirstName          bool `json:"showFirstName"`
	ShowDescription        bool `json:"showDescription"`
	AllowCalls             bool `json:"allowCalls"`
	AllowWhatsApp          bool `json:"allowWhatsApp"`
	AllowAnonymousMessages bool `json:"allowAnonymousMessages"`
	ShowPhone              bool `json:"showPhone"`
	ShowEmail              bool `json:"showEmail"`
}

func DefaultPrivacySettings() PrivacySettings {
	return PrivacySettings{
		ShowFirstName:          true,
		ShowDescription:        true,
		AllowCalls:             false,
		AllowWhatsApp:          true,
		AllowAnonymousMessages: true,
		ShowPhone:              false,
		ShowEmail:              false,
	}
}

// Tag is looked up by its public, unguessable TagID (never by its internal
// database ID) on every finder-facing route. OwnerID is nullable: a tag
// row can exist "unclaimed" if it was pre-seeded from a batch of printed
// physical tags before anyone registers it.
type Tag struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey"`
	TagID       string     `gorm:"type:varchar(32);uniqueIndex;not null"`
	OwnerID     *uuid.UUID `gorm:"type:uuid;index"`
	Owner       *User      `gorm:"foreignKey:OwnerID"`
	Category    TagCategory `gorm:"type:varchar(32);not null"`
	DisplayName string      `gorm:"type:varchar(120);not null"`
	Description string      `gorm:"type:text"`
	Status      TagStatus   `gorm:"type:varchar(16);not null;default:active"`
	LostMode    bool        `gorm:"not null;default:false"`

	// Category-specific fields (pet name/breed, device brand/model, etc.)
	// live in JSONB so the schema doesn't need to change as categories grow.
	Metadata datatypes.JSONType[map[string]string] `gorm:"type:jsonb;not null;default:'{}'"`
	Privacy  datatypes.JSONType[PrivacySettings]   `gorm:"type:jsonb;not null"`

	// Optional, tag-specific contact details. Deliberately separate from
	// the owner's account (a User has no phone field) since someone may
	// want a different number surfaced for, say, a pet tag vs a laptop
	// sticker. Only ever exposed publicly when the matching Privacy flag
	// (ShowPhone / ShowEmail) is enabled.
	ContactPhone string `gorm:"type:varchar(32)"`
	ContactEmail string `gorm:"type:varchar(255)"`

	LastScanAt *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time

	ScanEvents      []TagScanEvent      `gorm:"foreignKey:TagID;references:TagID"`
	ContactRequests []TagContactRequest `gorm:"foreignKey:TagID;references:TagID"`
}

func (t *Tag) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	if t.Status == "" {
		t.Status = StatusActive
	}
	return nil
}

// IsOwnedBy reports whether the given user owns this tag. Every mutating
// endpoint under /api/my/tags/:tag_id must check this before acting.
func (t *Tag) IsOwnedBy(userID uuid.UUID) bool {
	return t.OwnerID != nil && *t.OwnerID == userID
}
