package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	// Leer variables de entorno con fallback
	host := getEnv("DB_HOST", "localhost")
	user := getEnv("DB_USER", "biblioteca_user")
	password := getEnv("DB_PASSWORD", "biblioteca_pass")
	dbname := getEnv("DB_NAME", "biblioteca_db")
	port := getEnv("DB_PORT", "5432")

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, password, dbname, port,
	)

	var err error
	// Reintentar conexión (útil para esperar a que la DB esté lista en Docker)
	for i := 0; i < 10; i++ {
		DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			log.Println("✅ Conectado a PostgreSQL exitosamente")
			return
		}
		log.Printf("⏳ Esperando a la base de datos... intento %d/10", i+1)
		time.Sleep(2 * time.Second)
	}

	log.Fatal("❌ No se pudo conectar a la base de datos: ", err)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}