package initial

import (
	"database/sql"
	"fmt"
	_ "github.com/ClickHouse/clickhouse-go/v2"
	"go-base-api/global"
	"sync"
)

var (
	onceClickhouse sync.Once // Đảm bảo `InitDB` chỉ chạy một lần
)

func InitClickhouse() {
	onceClickhouse.Do(func() {
		// Get database connection details from environment variables
		config := global.Config.Clickhouse

		// Connect to the database

		dsn := fmt.Sprintf("%s:%s?username=%s&password=%s&database=%s",
			config.Host, config.Port, config.User, config.Password, config.Database)

		clickhouse, err := sql.Open("clickhouse", dsn)
		checkErrorPanic(err, "Failed to initialize clickhouse")

		global.Clickhouse = clickhouse
	})
}
