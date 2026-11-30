package repo

import (
	model "manufacturing-api/internal/platform/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepo struct {
	db *gorm.DB
}

type UserRepository interface {
	GetUserByEmail(email string) (*model.User, error)
}

func NewRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{
		db: db,
	}
}

func (r *UserRepo) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil

}

func (r *UserRepo) CreateUserIfNotExists(email, passwordHash string) (bool, error) {
	user := model.User{
		Email:        email,
		PasswordHash: passwordHash,
	}
	result := r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "email"}},
		DoNothing: true,
	}).Create(&user)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}
