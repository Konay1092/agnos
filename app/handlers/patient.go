package handlers

import (
	"net/http"

	"agnos/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SearchPatientHospitalA(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {

		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "id is required",
			})
			return
		}

		var patient models.Patient

		err := db.
			Where("national_id = ? OR passport_id = ?", id, id).
			First(&patient).Error

		if err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{
					"error": "patient not found",
				})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		// DIRECT RESPONSE (MATCH HOSPITAL A FORMAT)
		c.JSON(http.StatusOK, gin.H{
			"first_name_th":  patient.FirstNameTH,
			"middle_name_th": patient.MiddleNameTH,
			"last_name_th":   patient.LastNameTH,

			"first_name_en":  patient.FirstNameEN,
			"middle_name_en": patient.MiddleNameEN,
			"last_name_en":   patient.LastNameEN,

			"date_of_birth": patient.DateOfBirth,
			"patient_hn":    patient.PatientHN,

			"national_id":  patient.NationalID,
			"passport_id":  patient.PassportID,
			"phone_number": patient.PhoneNumber,
			"email":        patient.Email,
			"gender":       patient.Gender,
		})
	}
}
func SearchPatient(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {

		// 🔐 hospital_id comes from JWT (set by Auth middleware)
		hospitalID, exists := c.Get("hospital_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "hospital not found in token",
			})
			return
		}

		// Base query: SAME HOSPITAL ONLY (REQUIRED BY ASSIGNMENT)
		query := db.Model(&models.Patient{}).
			Where("hospital_id = ?", hospitalID)

		// =====================
		// EXACT MATCH FILTERS
		// =====================

		if v := c.Query("national_id"); v != "" {
			query = query.Where("national_id = ?", v)
		}

		if v := c.Query("passport_id"); v != "" {
			query = query.Where("passport_id = ?", v)
		}

		if v := c.Query("gender"); v != "" {
			query = query.Where("gender = ?", v)
		}

		if v := c.Query("email"); v != "" {
			query = query.Where("email = ?", v)
		}

		if v := c.Query("phone_number"); v != "" {
			query = query.Where("phone_number = ?", v)
		}

		if v := c.Query("patient_hn"); v != "" {
			query = query.Where("patient_hn = ?", v)
		}

		// =====================
		// PARTIAL MATCH FILTERS (ILIKE)
		// =====================

		if v := c.Query("first_name_th"); v != "" {
			query = query.Where("first_name_th ILIKE ?", "%"+v+"%")
		}

		if v := c.Query("middle_name_th"); v != "" {
			query = query.Where("middle_name_th ILIKE ?", "%"+v+"%")
		}

		if v := c.Query("last_name_th"); v != "" {
			query = query.Where("last_name_th ILIKE ?", "%"+v+"%")
		}

		if v := c.Query("first_name_en"); v != "" {
			query = query.Where("first_name_en ILIKE ?", "%"+v+"%")
		}

		if v := c.Query("middle_name_en"); v != "" {
			query = query.Where("middle_name_en ILIKE ?", "%"+v+"%")
		}

		if v := c.Query("last_name_en"); v != "" {
			query = query.Where("last_name_en ILIKE ?", "%"+v+"%")
		}

		// =====================
		// QUERY EXECUTION
		// =====================

		var patients []models.Patient
		if err := query.Find(&patients).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, patients)
	}
}
