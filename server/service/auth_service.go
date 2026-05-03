package service

import (
	"errors"

	"zest-server/config"
	"zest-server/dto"
	"zest-server/middleware"
	"zest-server/model"
	"zest-server/repository"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	userRepo *repository.UserRepo
	cfg      *config.JWTConfig
}

func NewAuthService(userRepo *repository.UserRepo, cfg *config.JWTConfig) *AuthService {
	return &AuthService{userRepo: userRepo, cfg: cfg}
}

func (s *AuthService) Register(req *dto.RegisterReq) (*dto.AuthResp, error) {
	_, err := s.userRepo.FindByUsername(req.Username)
	if err == nil {
		return nil, errors.New("username already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u := &model.User{Username: req.Username, PasswordHash: string(hash), Role: "user"}
	if err := s.userRepo.Create(u); err != nil {
		return nil, err
	}

	token, err := middleware.GenerateToken(u.ID, u.Username, u.Role, s.cfg)
	if err != nil {
		return nil, err
	}
	return &dto.AuthResp{Token: token, UserID: u.ID, Username: u.Username, Role: u.Role}, nil
}

func (s *AuthService) Login(req *dto.LoginReq) (*dto.AuthResp, error) {
	u, err := s.userRepo.FindByUsername(req.Username)
	if err != nil {
		return nil, errors.New("invalid username or password")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid username or password")
	}
	token, err := middleware.GenerateToken(u.ID, u.Username, u.Role, s.cfg)
	if err != nil {
		return nil, err
	}
	return &dto.AuthResp{Token: token, UserID: u.ID, Username: u.Username, Role: u.Role}, nil
}
