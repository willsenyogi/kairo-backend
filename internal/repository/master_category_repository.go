package repository

import (
	"kairo-backend/internal/model"

	"gorm.io/gorm"
)

type MasterCategoryRepository interface {
	GetAllCategories() ([]model.Category, error)
}

type masterCategoryRepository struct {
	db *gorm.DB
}

func InitMasterCategoryRepository(db *gorm.DB) MasterCategoryRepository {
	return &masterCategoryRepository{db: db}
}

func (r *masterCategoryRepository) GetAllCategories() ([]model.Category, error) {
	var categories []model.Category

	if err := r.db.Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}
