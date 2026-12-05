package handler

import (
	"errors"
	"kairo-backend/internal/response"
	"kairo-backend/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type MasterHandler struct {
	masterService service.MasterService
}

func InitMasterHandler(s service.MasterService) *MasterHandler {
	return &MasterHandler{
		masterService: s,
	}
}

func (h *MasterHandler) Provinces(c *gin.Context) {

	provinces, err := h.masterService.GetProvinces(c.Query("q"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Response{
			Status:  http.StatusInternalServerError,
			Method:  "GET",
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:         http.StatusOK,
		Method:         "GET",
		Success:        true,
		TotalDataIndex: len(provinces),
		Message:        "Provinces Retrieved Successfully",
		Data:           provinces,
	})
}

func (h *MasterHandler) Cities(c *gin.Context) {

	// Param validation
	provinceID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || provinceID == 0 {
		c.JSON(http.StatusBadRequest, response.Response{
			Status:  http.StatusBadRequest,
			Method:  "GET",
			Success: false,
			Message: "Invalid province id",
		})
		return
	}

	cities, err := h.masterService.GetCities(uint(provinceID), c.Query("q"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Response{
			Status:  http.StatusInternalServerError,
			Method:  "GET",
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:         http.StatusOK,
		Method:         "GET",
		Success:        true,
		TotalDataIndex: len(cities),
		Message:        "Cities Retrieved Successfully",
		Data:           cities,
	})
}

func (h *MasterHandler) Districts(c *gin.Context) {

	// Param validation
	cityID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || cityID == 0 {
		c.JSON(http.StatusBadRequest, response.Response{
			Status:  http.StatusBadRequest,
			Method:  "GET",
			Success: false,
			Message: "Invalid city id",
		})
		return
	}

	districts, err := h.masterService.GetDistricts(uint(cityID), c.Query("q"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Response{
			Status:  http.StatusInternalServerError,
			Method:  "GET",
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:         http.StatusOK,
		Method:         "GET",
		Success:        true,
		TotalDataIndex: len(districts),
		Message:        "Districts Retrieved Successfully",
		Data:           districts,
	})
}

func (h *MasterHandler) Subdistricts(c *gin.Context) {

	// Param validation
	districtID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || districtID == 0 {
		c.JSON(http.StatusBadRequest, response.Response{
			Status:  http.StatusBadRequest,
			Method:  "GET",
			Success: false,
			Message: "Invalid district id",
		})
		return
	}

	subdistricts, err := h.masterService.GetSubdistricts(uint(districtID), c.Query("q"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Response{
			Status:  http.StatusInternalServerError,
			Method:  "GET",
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:         http.StatusOK,
		Method:         "GET",
		Success:        true,
		TotalDataIndex: len(subdistricts),
		Message:        "Subdistricts Retrieved Successfully",
		Data:           subdistricts,
	})
}

func (h *MasterHandler) PostalCodes(c *gin.Context) {

	// Param validation
	subdistrictID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || subdistrictID == 0 {
		c.JSON(http.StatusBadRequest, response.Response{
			Status:  http.StatusBadRequest,
			Method:  "GET",
			Success: false,
			Message: "Invalid subdistrict id",
		})
		return
	}

	postalCodes, err := h.masterService.GetPostalCodes(uint(subdistrictID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Response{
			Status:  http.StatusInternalServerError,
			Method:  "GET",
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:         http.StatusOK,
		Method:         "GET",
		Success:        true,
		TotalDataIndex: len(postalCodes),
		Message:        "Postal Codes Retrieved Successfully",
		Data:           postalCodes,
	})
}

func (h *MasterHandler) RegionsByPostalCode(c *gin.Context) {

	regions, err := h.masterService.GetRegionsByPostalCode(c.Param("code"))
	if err != nil {
		// Postal code format validation (done in service)
		if errors.Is(err, service.ErrInvalidPostalCode) {
			c.JSON(http.StatusBadRequest, response.Response{
				Status:  http.StatusBadRequest,
				Method:  "GET",
				Success: false,
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, response.Response{
			Status:  http.StatusInternalServerError,
			Method:  "GET",
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:         http.StatusOK,
		Method:         "GET",
		Success:        true,
		TotalDataIndex: len(regions),
		Message:        "Regions Retrieved Successfully",
		Data:           regions,
	})
}
