package handler

import (
	"kairo-backend/internal/response"
	"kairo-backend/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MasterCategoryHandler struct {
	masterCategoryService service.MasterCategoryService
}

func InitMasterCategoryHandler(s service.MasterCategoryService) *MasterCategoryHandler {
	return &MasterCategoryHandler{
		masterCategoryService: s,
	}
}

func (h *MasterCategoryHandler) GetAllCategories(c *gin.Context) {
	categories, err := h.masterCategoryService.GetAllCategories()
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Response{
			Status:         http.StatusInternalServerError,
			Method:         "GET",
			Success:        false,
			TotalDataIndex: len(categories),
			Message:        err.Error(),
			Data:           categories,
		})
		return
	}

	if len(categories) == 0 {
		c.JSON(http.StatusNotFound, response.Response{
			Status:         http.StatusNotFound,
			Method:         "GET",
			Success:        true,
			TotalDataIndex: len(categories),
			Message:        "No categories available",
			Data:           categories,
		})
	}

	c.JSON(http.StatusOK, response.Response{
		Status:         http.StatusOK,
		Method:         "GET",
		Success:        true,
		TotalDataIndex: len(categories),
		Message:        "Categories successfully retrieved",
		Data:           categories,
	})
}
