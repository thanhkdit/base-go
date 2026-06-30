package initial

import (
	"fmt"
	"go-base-api/core/database"
	"go-base-api/global"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"sync"
)

var (
	onceDB sync.Once // Đảm bảo `InitDB` chỉ chạy một lần
)

func InitDB() {

	onceDB.Do(func() {
		// Get database connection details from environment variables
		dbConfig := global.Config.Mysql

		// Create the MySQL DSN
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", dbConfig.Username,
			dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.Dbname)

		// Connect to the database
		db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
		checkErrorPanic(err, "Failed to initialize database")

		// Perform a basic query to check the connection
		sqlDB, err := db.DB()
		checkErrorPanic(err, "Failed to get database instance")

		err = sqlDB.Ping()
		checkErrorPanic(err, "Database connection test failed")
		global.DB = db
		database.SetDb(global.DB)
	})

}
