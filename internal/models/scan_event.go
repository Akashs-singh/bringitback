package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ScanEventType string

const (
	EventScan          ScanEventType = "SCAN"
	EventContactOwner  ScanEventType = "CONTACT_OWNER"
	EventFoundReport   ScanEventType = "FOUND_REPORT"
)

// TagScanEvent is an append-only log of finder activity on a tag. It is
// intentionally minimal — no finder personal information is ever stored
// here, only what's needed for the owner to understand what happened and
// when. approximate_location and note are both entirely optional and
// finder-supplied.
type TagScanEvent struct {
	ID                  uuid.UUID     `gorm:"type:uuid;primaryKey"`
	TagID               string        `gorm:"type:varchar(32);index;not null"`
	EventType           ScanEventType `gorm:"type:varchar(20);not null"`
	ApproximateLocation string        `gorm:"type:varchar(255)"`
	Note                string        `gorm:"type:text"`
	UserAgent           string        `gorm:"type:varchar(255)"`
	CreatedAt           time.Time
}

func (e *TagScanEvent) BeforeCreate(tx *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}
