package config
import "os"
type Config struct{DBHost,DBUser,DBPass,DBName,DBPort,JWTSecret string}
func Load()Config{return Config{os.Getenv("DB_HOST"),os.Getenv("DB_USER"),os.Getenv("DB_PASSWORD"),os.Getenv("DB_NAME"),os.Getenv("DB_PORT"),os.Getenv("JWT_SECRET")}}