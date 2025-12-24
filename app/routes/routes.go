package routes

import (
	"agnos/handlers"
	"agnos/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Register(r *gin.Engine, db *gorm.DB, secret string) {
	r.GET("/api/hospitals", handlers.GetAllHospitals(db))

	r.POST("/api/staff/create", handlers.CreateStaff(db))
	r.POST("/api/staff/login", handlers.Login(db, secret))
	r.GET(
		"/hospital-a/patient/search/:id",
		middleware.Auth(secret),
		handlers.SearchPatientHospitalA(db),
	)

	r.GET("/api/patient/search", middleware.Auth(secret), handlers.SearchPatient(db))
}
