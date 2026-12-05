package repository

import (
	"kairo-backend/internal/model"
	"strings"

	"gorm.io/gorm"
)

type OptionDTO struct {
	ID   uint   `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type PostalCodeDTO struct {
	ID         uint   `json:"id"`
	PostalCode string `json:"postal_code"`
}

type RegionByPostalCodeDTO struct {
	PostalCode      string `json:"postal_code"`
	SubdistrictID   uint   `json:"subdistrict_id"`
	SubdistrictName string `json:"subdistrict_name"`
	DistrictID      uint   `json:"district_id"`
	DistrictName    string `json:"district_name"`
	CityID          uint   `json:"city_id"`
	CityName        string `json:"city_name"`
	ProvinceID      uint   `json:"province_id"`
	ProvinceName    string `json:"province_name"`
}

type MasterRepository struct {
	db *gorm.DB
}

func InitMasterRepository(db *gorm.DB) *MasterRepository {
	return &MasterRepository{db: db}
}

func likeName(q *gorm.DB, search string) *gorm.DB {
	search = strings.TrimSpace(search)
	if search == "" {
		return q
	}
	return q.Where("LOWER(name) LIKE ?", "%"+strings.ToLower(search)+"%")
}

// GET /provinces
func (r *MasterRepository) Provinces(search string) ([]OptionDTO, error) {
	out := []OptionDTO{} // empty slice -> JSON [] instead of null
	q := r.db.Model(&model.MasterProvince{}).Select("id, code, name")
	err := likeName(q, search).Order("name ASC").Scan(&out).Error
	return out, err
}

// GET /provinces/:id/cities
func (r *MasterRepository) CitiesByProvince(provinceID uint, search string) ([]OptionDTO, error) {
	out := []OptionDTO{}
	q := r.db.Model(&model.MasterCity{}).
		Select("id, code, name").
		Where("province_id = ?", provinceID)
	err := likeName(q, search).Order("name ASC").Scan(&out).Error
	return out, err
}

// GET /cities/:id/districts
func (r *MasterRepository) DistrictsByCity(cityID uint, search string) ([]OptionDTO, error) {
	out := []OptionDTO{}
	q := r.db.Model(&model.MasterDistrict{}).
		Select("id, code, name").
		Where("city_id = ?", cityID)
	err := likeName(q, search).Order("name ASC").Scan(&out).Error
	return out, err
}

// GET /districts/:id/subdistricts
func (r *MasterRepository) SubdistrictsByDistrict(districtID uint, search string) ([]OptionDTO, error) {
	out := []OptionDTO{}
	q := r.db.Model(&model.MasterSubdistrict{}).
		Select("id, code, name").
		Where("district_id = ?", districtID)
	err := likeName(q, search).Order("name ASC").Scan(&out).Error
	return out, err
}

// GET /subdistricts/:id/postal-codes  (via the join table)
func (r *MasterRepository) PostalCodesBySubdistrict(subdistrictID uint) ([]PostalCodeDTO, error) {
	out := []PostalCodeDTO{}
	err := r.db.Table("master_postal_codes AS pc").
		Select("pc.id, pc.postal_code").
		Joins("JOIN master_subdistrict_postal_codes AS sp ON sp.postal_code_id = pc.id").
		Where("sp.subdistrict_id = ?", subdistrictID).
		Order("pc.postal_code ASC").
		Scan(&out).Error
	return out, err
}

// GET /postal-codes/:code
func (r *MasterRepository) RegionsByPostalCode(code string) ([]RegionByPostalCodeDTO, error) {
	out := []RegionByPostalCodeDTO{}
	err := r.db.Table("master_subdistrict_postal_codes AS sp").
		Select(`pc.postal_code,
			sd.id AS subdistrict_id, sd.name AS subdistrict_name,
			d.id  AS district_id,    d.name  AS district_name,
			c.id  AS city_id,        c.name  AS city_name,
			p.id  AS province_id,    p.name  AS province_name`).
		Joins("JOIN master_postal_codes AS pc ON pc.id = sp.postal_code_id").
		Joins("JOIN master_subdistricts AS sd ON sd.id = sp.subdistrict_id").
		Joins("JOIN master_districts AS d ON d.id = sd.district_id").
		Joins("JOIN master_cities AS c ON c.id = d.city_id").
		Joins("JOIN master_provinces AS p ON p.id = c.province_id").
		Where("pc.postal_code = ?", code).
		Order("sd.name ASC").
		Scan(&out).Error
	return out, err
}
