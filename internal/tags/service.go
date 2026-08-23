package tags

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"github.com/bringitback/backend/internal/idgen"
	"github.com/bringitback/backend/internal/models"
	"github.com/bringitback/backend/internal/notifications"
)

var (
	ErrTagNotFound       = errors.New("tag not found")
	ErrTagAlreadyClaimed = errors.New("this tag has already been registered")
	ErrInvalidCategory   = errors.New("invalid category")
	ErrContactNotAllowed = errors.New("the owner hasn't enabled this contact method")
)

type Service struct {
	db            *gorm.DB
	notifications *notifications.Service
}

func NewService(db *gorm.DB, notif *notifications.Service) *Service {
	return &Service{db: db, notifications: notif}
}

// ---------------------------------------------------------------------------
// Finder-facing (public, no auth)
// ---------------------------------------------------------------------------

// GetPublicTag looks up a tag by its public ID. Returns ErrTagNotFound if
// the tag doesn't exist (physical tag not yet registered) OR if it exists
// but has been deleted — the two cases the frontend handles identically.
func (s *Service) GetPublicTag(tagID string) (*PublicTagResponse, error) {
	tag, err := s.findByTagID(tagID, true)
	if err != nil {
		return nil, err
	}
	resp := toPublicTagResponse(tag)
	return &resp, nil
}

// RecordScan logs that someone scanned this tag. Deliberately tolerant of
// unregistered tag IDs being scanned (still a SCAN event worth knowing
// about if the tag is ever registered later) — but we only log against
// tags that actually exist, to keep this table from filling with noise
// from arbitrary/garbage input.
func (s *Service) RecordScan(tagID, userAgent string) error {
	tag, err := s.findByTagID(tagID, false)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	event := &models.TagScanEvent{
		TagID:      tag.TagID,
		EventType:  models.EventScan,
		UserAgent:  truncate(userAgent, 255),
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(event).Error; err != nil {
			return err
		}
		return tx.Model(tag).Update("last_scan_at", now).Error
	})
}

// Contact handles "Contact Owner" — validates the requested method is
// actually enabled by the owner's privacy settings, records the request,
// and notifies the owner. It never returns the owner's raw contact details;
// for calls/WhatsApp the frontend already has what it needs from the public
// tag response (ContactOptions.Phone), gated the same way.
func (s *Service) Contact(tagID string, req ContactRequest) error {
	tag, err := s.findByTagID(tagID, true)
	if err != nil {
		return err
	}

	privacy := tag.Privacy.Data()
	switch req.Method {
	case models.ContactCall:
		if !privacy.AllowCalls {
			return ErrContactNotAllowed
		}
	case models.ContactWhatsApp:
		if !privacy.AllowWhatsApp {
			return ErrContactNotAllowed
		}
	case models.ContactAnonymous:
		if !privacy.AllowAnonymousMessages {
			return ErrContactNotAllowed
		}
	}

	contactRecord := &models.TagContactRequest{
		TagID:   tag.TagID,
		Method:  req.Method,
		Message: truncate(req.Message, 2000),
	}
	scanEvent := &models.TagScanEvent{
		TagID:     tag.TagID,
		EventType: models.EventContactOwner,
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(contactRecord).Error; err != nil {
			return err
		}
		return tx.Create(scanEvent).Error
	})
	if err != nil {
		return err
	}

	if tag.OwnerID != nil {
		_ = s.notifications.Notify(*tag.OwnerID, models.NotificationTagContact, map[string]string{
			"tagId":       tag.TagID,
			"displayName": tag.DisplayName,
			"method":      string(req.Method),
		})
	}

	return nil
}

// FoundReport handles "I Found This" — no account required, minimal data
// collected (only what the finder voluntarily provides).
func (s *Service) FoundReport(tagID string, req FoundReportRequest) error {
	tag, err := s.findByTagID(tagID, true)
	if err != nil {
		return err
	}

	event := &models.TagScanEvent{
		TagID:               tag.TagID,
		EventType:           models.EventFoundReport,
		ApproximateLocation: truncate(req.Location, 255),
		Note:                truncate(req.Note, 2000),
	}
	if err := s.db.Create(event).Error; err != nil {
		return err
	}

	if tag.OwnerID != nil {
		_ = s.notifications.Notify(*tag.OwnerID, models.NotificationTagFound, map[string]string{
			"tagId":       tag.TagID,
			"displayName": tag.DisplayName,
			"location":    req.Location,
		})
	}

	return nil
}

// ---------------------------------------------------------------------------
// Owner-facing (authenticated, ownership-checked)
// ---------------------------------------------------------------------------

// RegisterTag claims a tag ID for the given owner. If the physical tag was
// never pre-seeded in the database, this creates it. If it already exists
// but is unclaimed, this claims it. If it's already owned by anyone
// (including the same user), it refuses — registration is a one-time
// action; use UpdateTag to make changes afterwards.
func (s *Service) RegisterTag(tagID string, ownerID uuid.UUID, req RegisterTagRequest) (*OwnerTagResponse, error) {
	if !models.ValidCategories[req.Category] {
		return nil, ErrInvalidCategory
	}

	privacy := models.DefaultPrivacySettings()
	if req.Privacy != nil {
		privacy = req.Privacy.toModel()
	}
	if req.Metadata == nil {
		req.Metadata = map[string]string{}
	}

	var result models.Tag
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var existing models.Tag
		err := tx.Where("tag_id = ?", tagID).First(&existing).Error

		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			result = models.Tag{
				TagID:        tagID,
				OwnerID:      &ownerID,
				Category:     req.Category,
				DisplayName:  req.DisplayName,
				Description:  req.Description,
				Status:       models.StatusActive,
				Metadata:     datatypes.NewJSONType(req.Metadata),
				Privacy:      datatypes.NewJSONType(privacy),
				ContactPhone: req.ContactPhone,
				ContactEmail: req.ContactEmail,
			}
			return tx.Create(&result).Error

		case err != nil:
			return err

		case existing.OwnerID != nil:
			return ErrTagAlreadyClaimed

		default:
			existing.OwnerID = &ownerID
			existing.Category = req.Category
			existing.DisplayName = req.DisplayName
			existing.Description = req.Description
			existing.Status = models.StatusActive
			existing.Metadata = datatypes.NewJSONType(req.Metadata)
			existing.Privacy = datatypes.NewJSONType(privacy)
			existing.ContactPhone = req.ContactPhone
			existing.ContactEmail = req.ContactEmail
			result = existing
			return tx.Save(&result).Error
		}
	})
	if err != nil {
		return nil, err
	}

	resp := toOwnerTagResponse(&result)
	return &resp, nil
}

// NewTagID generates a fresh, unguessable public tag ID — used by an admin
// / manufacturing workflow to pre-seed a batch of physical tags before
// they're printed, and available here so the registration flow can also
// mint one on the fly in environments that support ad-hoc tag creation.
func (s *Service) NewTagID() (string, error) {
	for attempt := 0; attempt < 5; attempt++ {
		id, err := idgen.NewTagID()
		if err != nil {
			return "", err
		}
		var count int64
		if err := s.db.Model(&models.Tag{}).Where("tag_id = ?", id).Count(&count).Error; err != nil {
			return "", err
		}
		if count == 0 {
			return id, nil
		}
	}
	return "", errors.New("could not generate a unique tag ID, please retry")
}

func (s *Service) ListMyTags(ownerID uuid.UUID) ([]OwnerTagResponse, error) {
	var tagList []models.Tag
	if err := s.db.Where("owner_id = ?", ownerID).Order("created_at desc").Find(&tagList).Error; err != nil {
		return nil, err
	}

	out := make([]OwnerTagResponse, 0, len(tagList))
	for i := range tagList {
		out = append(out, toOwnerTagResponse(&tagList[i]))
	}
	return out, nil
}

func (s *Service) GetMyTag(tagID string, ownerID uuid.UUID) (*OwnerTagResponse, error) {
	tag, err := s.findOwnedTag(tagID, ownerID)
	if err != nil {
		return nil, err
	}
	resp := toOwnerTagResponse(tag)
	return &resp, nil
}

func (s *Service) UpdateMyTag(tagID string, ownerID uuid.UUID, req UpdateTagRequest) (*OwnerTagResponse, error) {
	tag, err := s.findOwnedTag(tagID, ownerID)
	if err != nil {
		return nil, err
	}

	tag.DisplayName = req.DisplayName
	tag.Description = req.Description
	if req.Metadata != nil {
		tag.Metadata = datatypes.NewJSONType(req.Metadata)
	}
	tag.Privacy = datatypes.NewJSONType(req.Privacy.toModel())
	tag.ContactPhone = req.ContactPhone
	tag.ContactEmail = req.ContactEmail

	if err := s.db.Save(tag).Error; err != nil {
		return nil, err
	}

	resp := toOwnerTagResponse(tag)
	return &resp, nil
}

// SetLostMode toggles lost mode and keeps `status` in sync so both the
// public tag page and the owner's dashboard read a single source of truth.
func (s *Service) SetLostMode(tagID string, ownerID uuid.UUID, lost bool) (*OwnerTagResponse, error) {
	tag, err := s.findOwnedTag(tagID, ownerID)
	if err != nil {
		return nil, err
	}

	tag.LostMode = lost
	if lost {
		tag.Status = models.StatusLost
	} else if tag.Status == models.StatusLost {
		tag.Status = models.StatusActive
	}

	if err := s.db.Save(tag).Error; err != nil {
		return nil, err
	}

	resp := toOwnerTagResponse(tag)
	return &resp, nil
}

// DisableTag turns a tag off. This is a soft state change, not a row
// deletion — a physical tag can't be un-printed, so "delete" here means
// "stop responding publicly", which is what DELETE /api/my/tags/:tag_id
// does from the owner's point of view.
func (s *Service) DisableTag(tagID string, ownerID uuid.UUID) error {
	tag, err := s.findOwnedTag(tagID, ownerID)
	if err != nil {
		return err
	}
	tag.Status = models.StatusDisabled
	tag.LostMode = false
	return s.db.Save(tag).Error
}

// EnableTag re-activates a previously disabled tag, making it publicly
// visible again. Only the owning user can call this.
func (s *Service) EnableTag(tagID string, ownerID uuid.UUID) (*OwnerTagResponse, error) {
	tag, err := s.findOwnedTag(tagID, ownerID)
	if err != nil {
		return nil, err
	}
	tag.Status = models.StatusActive
	if err := s.db.Save(tag).Error; err != nil {
		return nil, err
	}
	resp := toOwnerTagResponse(tag)
	return &resp, nil
}

func (s *Service) ListScanEvents(tagID string, ownerID uuid.UUID) ([]ScanEventResponse, error) {
	if _, err := s.findOwnedTag(tagID, ownerID); err != nil {
		return nil, err
	}

	var events []models.TagScanEvent
	if err := s.db.Where("tag_id = ?", tagID).Order("created_at desc").Limit(200).Find(&events).Error; err != nil {
		return nil, err
	}

	out := make([]ScanEventResponse, 0, len(events))
	for i := range events {
		out = append(out, toScanEventResponse(&events[i]))
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

func (s *Service) findByTagID(tagID string, preloadOwner bool) (*models.Tag, error) {
	q := s.db
	if preloadOwner {
		q = q.Preload("Owner")
	}
	var tag models.Tag
	err := q.Where("tag_id = ?", tagID).First(&tag).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTagNotFound
	}
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

// findOwnedTag returns ErrTagNotFound both when the tag doesn't exist and
// when it exists but isn't owned by ownerID. Collapsing these cases avoids
// confirming to a non-owner (e.g. someone probing tag IDs) that a private
// tag exists at all.
func (s *Service) findOwnedTag(tagID string, ownerID uuid.UUID) (*models.Tag, error) {
	tag, err := s.findByTagID(tagID, false)
	if err != nil {
		return nil, err
	}
	if !tag.IsOwnedBy(ownerID) {
		return nil, ErrTagNotFound
	}
	return tag, nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
