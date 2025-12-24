package database
import("fmt";"agnos/config";"gorm.io/driver/postgres";"gorm.io/gorm")
func Connect(c config.Config)*gorm.DB{dsn:=fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",c.DBHost,c.DBUser,c.DBPass,c.DBName,c.DBPort);db,_:=gorm.Open(postgres.Open(dsn),&gorm.Config{});return db}