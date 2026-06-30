package database

import (
	"fmt"
	"log"
	"os"
	"sync"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	dbInstance *gorm.DB
	once       sync.Once // Đảm bảo `InitDB` chỉ chạy một lần
)

var DB *gorm.DB

func initDB() {
	once.Do(func() {
		// Get database connection details from environment variables
		dbUser := os.Getenv("DB_USER")
		dbPassword := os.Getenv("DB_PASSWORD")
		dbHost := os.Getenv("DB_HOST")
		dbPort := os.Getenv("DB_PORT")
		dbName := os.Getenv("DB_NAME")

		// log.Fatalf(dbPassword)

		// Create the MySQL DSN
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", dbUser, dbPassword, dbHost, dbPort, dbName)

		// Connect to the database
		var err error

		dbInstance, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err != nil {
			log.Fatalf("Failed to initialize database: %v", err)
		}

		// Print the connection details
		// fmt.Println("Database connected successfully:")
		// fmt.Printf("Host: %s, Port: %s, User: %s, DB Name: %s\n", dbHost, dbPort, dbUser, dbName)

		// Perform a basic query to check the connection
		sqlDB, err := dbInstance.DB()
		if err != nil {
			log.Fatalf("Failed to get database instance: %v", err)
		}
		if err = sqlDB.Ping(); err != nil {
			log.Fatalf("Database connection test failed: %v", err)
		}
	})
}

// GetDB trả về kết nối cơ sở dữ liệu
func GetDB() *gorm.DB {
	if dbInstance == nil {
		initDB() // Nếu chưa được khởi tạo, gọi InitDB()
	}

	DB = dbInstance

	return dbInstance
}

func SetDb(db *gorm.DB) {
	dbInstance = db
}
