package service

import (
	"errors"
	"kairo-backend/internal/repository"
	"strings"
)

var ErrInvalidPostalCode = errors.New("postal code must be 5 digits")

type MasterRepository interface {
	Provinces(search string) ([]repository.OptionDTO, error)
	CitiesByProvince(provinceID uint, search string) ([]repository.OptionDTO, error)
	DistrictsByCity(cityID uint, search string) ([]repository.OptionDTO, error)
	SubdistrictsByDistrict(districtID uint, search string) ([]repository.OptionDTO, error)
	PostalCodesBySubdistrict(subdistrictID uint) ([]repository.PostalCodeDTO, error)
	RegionsByPostalCode(code string) ([]repository.RegionByPostalCodeDTO, error)
}

type MasterService interface {
	GetProvinces(search string) ([]repository.OptionDTO, error)
	GetCities(provinceID uint, search string) ([]repository.OptionDTO, error)
	GetDistricts(cityID uint, search string) ([]repository.OptionDTO, error)
	GetSubdistricts(districtID uint, search string) ([]repository.OptionDTO, error)
	GetPostalCodes(subdistrictID uint) ([]repository.PostalCodeDTO, error)
	GetRegionsByPostalCode(code string) ([]repository.RegionByPostalCodeDTO, error)
}

type masterService struct {
	masterRepo MasterRepository
}

func InitMasterService(r MasterRepository) MasterService {
	return &masterService{
		masterRepo: r,
	}
}

func (s *masterService) GetProvinces(search string) ([]repository.OptionDTO, error) {
	return s.masterRepo.Provinces(strings.TrimSpace(search))
}

func (s *masterService) GetCities(provinceID uint, search string) ([]repository.OptionDTO, error) {
	return s.masterRepo.CitiesByProvince(provinceID, strings.TrimSpace(search))
}

func (s *masterService) GetDistricts(cityID uint, search string) ([]repository.OptionDTO, error) {
	return s.masterRepo.DistrictsByCity(cityID, strings.TrimSpace(search))
}

func (s *masterService) GetSubdistricts(districtID uint, search string) ([]repository.OptionDTO, error) {
	return s.masterRepo.SubdistrictsByDistrict(districtID, strings.TrimSpace(search))
}

func (s *masterService) GetPostalCodes(subdistrictID uint) ([]repository.PostalCodeDTO, error) {
	return s.masterRepo.PostalCodesBySubdistrict(subdistrictID)
}

func (s *masterService) GetRegionsByPostalCode(code string) ([]repository.RegionByPostalCodeDTO, error) {
	code = strings.TrimSpace(code)
	if len(code) != 5 || strings.Trim(code, "0123456789") != "" {
		return nil, ErrInvalidPostalCode
	}
	return s.masterRepo.RegionsByPostalCode(code)
}
