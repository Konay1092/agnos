package handlers

import (
	"net/http"
	"strconv"

	"agnos/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetAllHospitals(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {

		// =====================
		// PAGINATION PARAMS
		// =====================
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

		if page < 1 {
			page = 1
		}
		if limit < 1 {
			limit = 10
		}

		offset := (page - 1) * limit

		// =====================
		// TOTAL COUNT
		// =====================
		var total int64
		db.Model(&models.Hospital{}).Count(&total)

		// =====================
		// QUERY DATA
		// =====================
		var hospitals []models.Hospital
		if err := db.
			Limit(limit).
			Offset(offset).
			Order("created_at DESC").
			Find(&hospitals).Error; err != nil {

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		// =====================
		// RESPONSE
		// =====================
		c.JSON(http.StatusOK, gin.H{
			"data": hospitals,
			"pagination": gin.H{
				"page":       page,
				"limit":      limit,
				"total":      total,
				"total_page": (total + int64(limit) - 1) / int64(limit),
			},
		})
	}
}
