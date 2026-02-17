package service

import (
	"cafe/internal/dto/request"
	"cafe/internal/dto/response"
	"cafe/internal/models"
	"cafe/internal/repository"
	"cafe/internal/utils"
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// interface contract
type AuthService interface {
	Register(ctx context.Context, req request.RegisterRequest) (*response.RegisterResponse, error)
	Login(ctx context.Context, req request.LoginRequest) (*response.LoginResponse, error)
	VerifyEmail(ctx context.Context, token string) error
}

// struct/class
type AuthServiceImpl struct {
	UserRepository repository.UserRepository
}

// constructor
func NewAuthServiceImpl(userRepository repository.UserRepository) AuthService {
	return &AuthServiceImpl{
		UserRepository: userRepository,
	}
}

// REGISTER
// 1. check if user already exist (repository)
// 2. hash password
// 3. generate random token
// 4. mapping dto request to model
// 5. create new user (repository)
// 6. send link for email activation (concurrent)
// 7. mapping model to dto response

func (s *AuthServiceImpl) Register(ctx context.Context, req request.RegisterRequest) (*response.RegisterResponse, error) {
	// 1
	userExist, err := s.UserRepository.FindByEmail(ctx, req.Email)
	if userExist != nil && err == nil {
		return nil, errors.New("email already registered")
	}

	// 2
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 3
	verifToken := uuid.New().String()

	// 4
	user := &models.User{
		Email:             req.Email,
		PasswordHash:      string(hashedPassword),
		FullName:          req.FullName,
		Phone:             req.Phone,
		Role:              models.RoleCustomer,
		IsEmailVerified:   false,
		VerificationToken: verifToken,
	}

	// 5
	user, err = s.UserRepository.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	// 6
	verifLink := fmt.Sprintf("http://localhost:8050/api/auth/verify-email?token=%s", verifToken)
	go func() {
		err := utils.SendVerificationEmail(user.Email, verifLink)
		if err != nil {
			log.Println("Error sending verification email", err)
		} else {
			log.Println("Verification email sent")
		}
	}()
	// 7
	responses := &response.RegisterResponse{
		Msg: "Registration successful. Please check your email to verify account.",
	}

	return responses, nil

}

// LOGIN
// 1. Find Email
// 2. Compare password
// 3. Check email activation
// 4. Check User Activation
// 5. Check user role (if not matches forbid)
// 6. If user role is admin, find the branch id
// 7. Generate Token
// 8. mapping model to dto response
func (s *AuthServiceImpl) Login(ctx context.Context, req request.LoginRequest) (*response.LoginResponse, error) {
	// 1
	user, err := s.UserRepository.FindByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid email or password")
		}
		return nil, err
	}

	// 2
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// 3
	if !user.IsEmailVerified {
		return nil, errors.New("please verify your email first")
	}

	// 4
	if !user.IsActive {
		return nil, errors.New("user is inactive")
	}

	// 5
	if req.Role != string(user.Role) {
		return nil, errors.New("invalid role")
	}

	// 6
	var branchId = uuid.Nil
	if user.Role == "ADMIN" {
		fBranchId, err := s.UserRepository.FindActiveBranchByUserID(ctx, user.ID)
		if err != nil {
			return nil, errors.New("branch not found")
		} else {
			branchId = fBranchId
		}
	}

	// 7
	token, err := utils.GenerateToken(user.ID, user.Email, string(user.Role), branchId)
	if err != nil {
		return nil, err
	}

	// 8
	responses := &response.LoginResponse{
		Token: token,
	}

	return responses, nil
}

// VERIFY EMAIL
// 1. find user by token that provided in the link
// 2. activate the user email and remove the user verification token
func (s *AuthServiceImpl) VerifyEmail(ctx context.Context, token string) error {
	// 1
	user, err := s.UserRepository.FindByVerificationToken(ctx, token)
	if err != nil {
		return errors.New("invalid or expired verification token")
	}

	// 2
	err = s.UserRepository.ActivateUserEmail(ctx, user.ID)
	if err != nil {
		return err
	}

	return nil

}
