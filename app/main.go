
package main
import (
 "agnos/config"
 "agnos/database"
 "agnos/models"
 "agnos/routes"
 "github.com/gin-gonic/gin"
)
func main() {
 cfg := config.Load()
 db := database.Connect(cfg)
 db.AutoMigrate(&models.Hospital{}, &models.Staff{}, &models.Patient{})
 r := gin.Default()
 routes.Register(r, db, cfg.JWTSecret)
 r.Run(":8080")
}
