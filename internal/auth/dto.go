package auth

import (
	"time"

	"github.com/google/uuid"

	"github.com/bringitback/backend/internal/models"
)

type SignupRequest struct {
	Name            string `json:"name" binding:"required,min=1,max=120"`
	Email           string `json:"email" binding:"omitempty,email,max=255"`
	PhoneNumber     string `json:"phone_number" binding:"required,number,len=10"`
	Password        string `json:"password" binding:"required,min=8,max=72"`
	ConfirmPassword string `json:"confirmPassword" binding:"required,eqfield=Password"`
}

// LoginRequest accepts an email, a phone number, or both; at least one is
// required. If both are sent, both must match the same account.
type LoginRequest struct {
	Email       string `json:"email" binding:"required_without=PhoneNumber,omitempty,email"`
	PhoneNumber string `json:"phone_number" binding:"required_without=Email,omitempty,number,len=10"`
	Password    string `json:"password" binding:"required"`
}

// UserResponse is the only shape of a User that ever leaves this service.
// It deliberately excludes the password hash.
type UserResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Email       string    `json:"email,omitempty"`
	PhoneNumber string    `json:"phone_number"`
	CreatedAt   time.Time `json:"createdAt"`
}

func toUserResponse(u *models.User) UserResponse {
	email := ""
	if u.Email != nil {
		email = *u.Email
	}
	return UserResponse{
		ID:          u.ID,
		Name:        u.Name,
		Email:       email,
		PhoneNumber: u.PhoneNumber,
		CreatedAt:   u.CreatedAt,
	}
}
