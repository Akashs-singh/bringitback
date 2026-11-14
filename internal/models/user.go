package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents an owner account. Passwords are never stored in
// plaintext — only a bcrypt hash. This struct is never returned directly
// from a handler; see auth.UserResponse for the safe public shape.
type User struct {
	ID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name string    `gorm:"type:varchar(120);not null"`
	// Email is optional. It is stored as NULL (nil) when not provided, since
	// Postgres unique indexes allow multiple NULLs but not repeated ''.
	Email *string `gorm:"type:varchar(255);uniqueIndex"`
	// PhoneNumber is unique among users that have one. The partial index
	// skips '' so accounts created before this field existed don't collide.
	PhoneNumber  string `gorm:"type:varchar(32);not null;default:'';uniqueIndex:idx_users_phone_number,where:phone_number <> ''"`
	PasswordHash string `gorm:"type:varchar(255);not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time

	Tags []Tag `gorm:"foreignKey:OwnerID"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}
