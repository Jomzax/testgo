package service

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"test/internal/models"
	"test/internal/repository"
)

const tokenExpiry = 24 * time.Hour

var CookieMaxAge = int(tokenExpiry.Seconds())

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrUsernameTaken = errors.New("username already taken")

type StaffService struct {
	repo      repository.StaffRepository
	jwtSecret []byte
}

func NewStaffService(repo repository.StaffRepository, jwtSecret string) *StaffService {
	return &StaffService{repo: repo, jwtSecret: []byte(jwtSecret)}
}

func (s *StaffService) Create(ctx context.Context, input models.StaffCreateInput) (*models.Staff, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	staff, err := s.repo.Create(ctx, input.Username, string(hash), input.HospitalID)
	if err != nil {
		return nil, ErrUsernameTaken
	}
	return staff, nil
}

func (s *StaffService) Login(ctx context.Context, input models.StaffLoginInput) (string, error) {
	staff, err := s.repo.FindByUsernameAndHospital(ctx, input.Username, input.HospitalID)
	if errors.Is(err, repository.ErrNotFound) {
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(staff.PasswordHash), []byte(input.Password)); err != nil {
		return "", ErrInvalidCredentials
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"staff_id":    staff.ID,
		"hospital_id": staff.HospitalID,
		"username":    staff.Username,
		"exp":         time.Now().Add(tokenExpiry).Unix(),
	})

	return token.SignedString(s.jwtSecret)
}
