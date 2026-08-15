package notifications

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"github.com/google/uuid"

	"github.com/bringitback/backend/internal/models"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// Notify creates an in-app notification for a user. This is deliberately
// the only thing it does today — no email/SMS/push side effects — so it's
// safe to call synchronously from request handlers. When those channels
// are added (see the product plan's "future-ready architecture" section),
// this is the single place to fan a notification out to them, most likely
// by publishing to a queue instead of sending inline.
func (s *Service) Notify(userID uuid.UUID, notifType models.NotificationType, payload map[string]string) error {
	n := &models.Notification{
		UserID:  userID,
		Type:    notifType,
		Payload: datatypes.NewJSONType(payload),
	}
	return s.db.Create(n).Error
}
