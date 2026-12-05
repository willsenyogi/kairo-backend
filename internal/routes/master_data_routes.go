package routes

import (
	"kairo-backend/internal/handler"

	"github.com/gin-gonic/gin"
)

func MasterRoutes(r *gin.Engine, masterHandler *handler.MasterHandler, masterCategory *handler.MasterCategoryHandler) {
	master := r.Group("/master")

	{
		master.GET("/provinces", masterHandler.Provinces)
		master.GET("/provinces/:id/cities", masterHandler.Cities)
		master.GET("/cities/:id/districts", masterHandler.Districts)
		master.GET("/districts/:id/subdistricts", masterHandler.Subdistricts)
		master.GET("/subdistricts/:id/postal-codes", masterHandler.PostalCodes)
		master.GET("/postal-codes/:code", masterHandler.RegionsByPostalCode)

		master.GET("/categories", masterCategory.GetAllCategories)
	}
}
