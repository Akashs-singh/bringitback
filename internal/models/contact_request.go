package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ContactMethod string

const (
	ContactCall      ContactMethod = "call"
	ContactWhatsApp  ContactMethod = "whatsapp"
	ContactAnonymous ContactMethod = "anonymous_message"
)

// TagContactRequest records that a finder reached out, and — for anonymous
// messages — the message body. The finder never needs an account and their
// contact details are never captured; the platform mediates the exchange.
type TagContactRequest struct {
	ID        uuid.UUID     `gorm:"type:uuid;primaryKey"`
	TagID     string        `gorm:"type:varchar(32);index;not null"`
	Method    ContactMethod `gorm:"type:varchar(24);not null"`
	Message   string        `gorm:"type:text"`
	CreatedAt time.Time
}

func (c *TagContactRequest) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}
