package handlers

import (
	"agnos/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func CreateStaff(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {

		// =====================
		// REQUEST BODY
		// =====================
		var req struct {
			Username   string    `json:"username" binding:"required"`
			Password   string    `json:"password" binding:"required"`
			HospitalID uuid.UUID `json:"hospital_id" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid request body",
			})
			return
		}

		// =====================
		// CHECK HOSPITAL EXISTS
		// =====================
		var hospital models.Hospital
		if err := db.First(&hospital, "id = ?", req.HospitalID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "hospital_id does not exist",
			})
			return
		}

		// =====================
		// CHECK USERNAME EXISTS IN SAME HOSPITAL
		// =====================
		var existing models.Staff
		err := db.Where(
			"username = ? AND hospital_id = ?",
			req.Username,
			req.HospitalID,
		).First(&existing).Error

		if err == nil {
			// found existing staff
			c.JSON(http.StatusConflict, gin.H{
				"error": "username already exists in this hospital",
			})
			return
		}

		if err != nil && err != gorm.ErrRecordNotFound {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		// =====================
		// HASH PASSWORD
		// =====================
		hash, err := bcrypt.GenerateFromPassword(
			[]byte(req.Password),
			bcrypt.DefaultCost,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to hash password",
			})
			return
		}

		// =====================
		// CREATE STAFF
		// =====================
		staff := models.Staff{
			ID:           uuid.New(),
			Username:     req.Username,
			PasswordHash: string(hash),
			HospitalID:   req.HospitalID,
		}

		if err := db.Create(&staff).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		// =====================
		// RESPONSE (NO PASSWORD)
		// =====================
		c.JSON(http.StatusCreated, gin.H{
			"id":          staff.ID,
			"username":    staff.Username,
			"hospital_id": staff.HospitalID,
			"created_at":  staff.CreatedAt,
		})
	}
}
func Login(db *gorm.DB, secret string) gin.HandlerFunc {
	return func(c *gin.Context) {

		// =====================
		// REQUEST BODY
		// =====================
		var req struct {
			Username   string `json:"username" binding:"required"`
			Password   string `json:"password" binding:"required"`
			HospitalID string `json:"hospital_id" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid request body",
			})
			return
		}

		// =====================
		// FIND STAFF
		// =====================
		var staff models.Staff
		err := db.Where(
			"username = ? AND hospital_id = ?",
			req.Username,
			req.HospitalID,
		).First(&staff).Error

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid username, hospital, or password",
			})
			return
		}

		// =====================
		// PASSWORD CHECK
		// =====================
		if err := bcrypt.CompareHashAndPassword(
			[]byte(staff.PasswordHash),
			[]byte(req.Password),
		); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid username, hospital, or password",
			})
			return
		}

		// =====================
		// JWT TOKEN
		// =====================
		claims := jwt.MapClaims{
			"staff_id":    staff.ID.String(),
			"hospital_id": staff.HospitalID.String(),
			"exp":         time.Now().Add(24 * time.Hour).Unix(),
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signedToken, err := token.SignedString([]byte(secret))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to generate token",
			})
			return
		}

		// =====================
		// RESPONSE
		// =====================
		c.JSON(http.StatusOK, gin.H{
			"staff": gin.H{
				"id":          staff.ID,
				"username":    staff.Username,
				"hospital_id": staff.HospitalID,
				"created_at":  staff.CreatedAt,
			},
			"token": signedToken,
		})
	}
}
