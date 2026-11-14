package auth

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"github.com/bringitback/backend/internal/models"
)

var (
	ErrEmailTaken         = errors.New("an account with this email already exists")
	ErrPhoneTaken         = errors.New("an account with this phone number already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (s *Service) Signup(req SignupRequest) (*models.User, error) {
	email := normalizeEmail(req.Email)
	var emailPtr *string
	if email != "" {
		emailPtr = &email
	}

	if err := s.checkIdentifiersFree(email, req.PhoneNumber); err != nil {
		return nil, err
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:         strings.TrimSpace(req.Name),
		Email:        emailPtr,
		PhoneNumber:  req.PhoneNumber,
		PasswordHash: hash,
	}
	if err := s.db.Create(user).Error; err != nil {
		// A concurrent signup can win the race past the check above; the
		// unique indexes are the source of truth, so work out which one hit.
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			if ferr := s.checkIdentifiersFree(email, req.PhoneNumber); ferr != nil {
				return nil, ferr
			}
		}
		return nil, err
	}

	return user, nil
}

// checkIdentifiersFree returns ErrEmailTaken or ErrPhoneTaken if another
// account already uses the given email or phone number.
func (s *Service) checkIdentifiersFree(email, phone string) error {
	var count int64
	if email != "" {
		if err := s.db.Model(&models.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrEmailTaken
		}
	}

	if err := s.db.Model(&models.User{}).Where("phone_number = ?", phone).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return ErrPhoneTaken
	}
	return nil
}

func (s *Service) Login(req LoginRequest) (*models.User, error) {
	query := s.db
	if req.Email != "" {
		query = query.Where("email = ?", normalizeEmail(req.Email))
	}
	if req.PhoneNumber != "" {
		query = query.Where("phone_number = ?", req.PhoneNumber)
	}

	var user models.User
	err := query.First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	if !CheckPassword(user.PasswordHash, req.Password) {
		return nil, ErrInvalidCredentials
	}

	return &user, nil
}

func (s *Service) GetByID(id string) (*models.User, error) {
	var user models.User
	if err := s.db.Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
