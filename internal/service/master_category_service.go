package service

import (
	"kairo-backend/internal/model"
	"kairo-backend/internal/repository"
)

type MasterCategoryService interface {
	GetAllCategories() ([]model.Category, error)
}

type masterCategoryService struct {
	masterCategoryRepo repository.MasterCategoryRepository
}

func InitMasterCategoryService(masterCategoryRepo repository.MasterCategoryRepository) MasterCategoryService {
	return &masterCategoryService{
		masterCategoryRepo: masterCategoryRepo,
	}
}

func (s *masterCategoryService) GetAllCategories() ([]model.Category, error) {
	categories, err := s.masterCategoryRepo.GetAllCategories()
    if err != nil {
        return nil, err
    }

    return categories, nil
}
