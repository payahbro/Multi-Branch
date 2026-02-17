package repository

import (
	"cafe/internal/models"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// interface contract
type UserRepository interface {
	CreateUser(ctx context.Context, user *models.User) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindActiveBranchByUserID(ctx context.Context, userID uuid.UUID) (uuid.UUID, error)
	FindByVerificationToken(ctx context.Context, token string) (*models.User, error)
	ActivateUserEmail(ctx context.Context, userID uuid.UUID) error
}

// struct/class
type UserRepositoryImpl struct {
	DB *gorm.DB
}

// constructor
func NewUserRepositoryImpl(db *gorm.DB) UserRepository {
	return &UserRepositoryImpl{
		DB: db,
	}
}

// method of struct/class for fill the contract
func (u *UserRepositoryImpl) CreateUser(ctx context.Context, user *models.User) (*models.User, error) {
	// INSERT INTO user VALUES(..)
	r := u.DB.WithContext(ctx).Create(user)
	if r.Error != nil {
		return nil, r.Error
	}

	return user, nil
}

func (u *UserRepositoryImpl) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User

	// SELECT * FROM users WHERE email = '...' ORDER BY id ASC LIMIT 1
	r := u.DB.WithContext(ctx).Where("email = ?", email).First(&user)
	return &user, r.Error
}

func (u *UserRepositoryImpl) FindActiveBranchByUserID(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	var branchUser models.BranchUser

	// SELECT branch_id FROM branch_users
	// WHERE user_id = $1 AND is_active = true
	// ORDER BY branch_id
	// LIMIT 1
	err := u.DB.WithContext(ctx).
		Select("branch_id").
		Where("user_id = ? AND is_active = ?", userID, true).
		Order("branch_id").
		First(&branchUser).Error

	if err != nil {
		return uuid.Nil, err
	}

	return branchUser.BranchID, nil
}

func (u *UserRepositoryImpl) FindByVerificationToken(ctx context.Context, token string) (*models.User, error) {
	var user models.User

	// SELECT * FROM user WHERE verification_token = $1
	err := u.DB.WithContext(ctx).
		Where("verification_token = ?", token).
		First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (u *UserRepositoryImpl) ActivateUserEmail(ctx context.Context, userID uuid.UUID) error {

	//	UPDATE users
	//	SET
	//    is_email_verified = TRUE,
	//    verification_token = ''
	//	WHERE user_id = $1;
	return u.DB.WithContext(ctx).Model(&models.User{}).
		Where("id = ?", userID).
		Select("is_email_verified", "verification_token").
		Updates(models.User{
			IsEmailVerified:   true,
			VerificationToken: "",
		}).Error
}
