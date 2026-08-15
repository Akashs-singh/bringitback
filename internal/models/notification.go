package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type NotificationType string

const (
	NotificationTagScanned  NotificationType = "tag_scanned"
	NotificationTagContact  NotificationType = "tag_contact_request"
	NotificationTagFound    NotificationType = "tag_found_report"
)

// Notification is a durable, in-app record of something the owner should
// know about. It's deliberately transport-agnostic: the notifications
// package can later fan these out over email/SMS/push without changing
// this schema.
type Notification struct {
	ID        uuid.UUID                          `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID                          `gorm:"type:uuid;index;not null"`
	Type      NotificationType                   `gorm:"type:varchar(32);not null"`
	Payload   datatypes.JSONType[map[string]string] `gorm:"type:jsonb;not null;default:'{}'"`
	ReadAt    *time.Time
	CreatedAt time.Time
}

func (n *Notification) BeforeCreate(tx *gorm.DB) error {
	if n.ID == uuid.Nil {
		n.ID = uuid.New()
	}
	return nil
}
