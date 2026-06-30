package initial

import (
	"go-base-api/common/settings"
	"go-base-api/global"
	"log"
	"os"
	"strconv"
	"time"
)

func LoadConfig() {
	global.Config = settings.Config{
		Server: settings.ServerSettings{
			Env:                          os.Getenv("ENV"),
			GinMode:                      os.Getenv("GIN_MODE"),
			Port:                         os.Getenv("PORT"),
			ScaleoApiUrl:                 os.Getenv("SCALEO_API_URL"),
			FirebasePrivateKeysDirectory: os.Getenv("FIREBASE_PRIVATE_KEYS_DIRECTORY"),
		},
		Mysql: settings.MySqlSettings{
			Username: os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			Host:     os.Getenv("DB_HOST"),
			Port:     getIntEnv("DB_PORT", 3306),
			Dbname:   os.Getenv("DB_NAME"),
		},
		Clickhouse: settings.ClickhouseSettings{
			Database:        os.Getenv("CLICKHOUSE_DATABASE"),
			DatabaseModules: os.Getenv("CLICKHOUSE_DATABASE_MODULES"),
			Host:            os.Getenv("CH_HOST"),
			Port:            os.Getenv("CH_PORT"),
			User:            os.Getenv("CH_USER"),
			Password:        os.Getenv("CH_PASS"),
		},
		Redis: settings.RedisSetting{
			Host:        os.Getenv("REDIS_HOST"),
			Port:        getIntEnv("REDIS_PORT", 6382),
			Password:    os.Getenv("REDIS_PASSWORD"),
			Database:    getIntEnv("REDIS_DATABASES", 10),
			PoolSize:    getIntEnv("REDIS_POOL_SIZE", 10),
			MaxIdle:     getIntEnv("REDIS_MAX_IDLE", 10),   // Giả sử mặc định là 10
			MaxActive:   getIntEnv("REDIS_MAX_ACTIVE", 50), // Giả sử mặc định là 50
			IdleTimeout: ConvertToDuration(os.Getenv("REDIS_IDLE_TIMEOUT")),
		},
		Smtp: settings.SmtpSettings{
			Host:         os.Getenv("SMTP_HOST"),
			Port:         getIntEnv(os.Getenv("SMTP_PORT"), 587), // Mặc định là 587
			User:         os.Getenv("SMTP_USER"),
			Password:     os.Getenv("SMTP_PASSWORD"),
			MailFrom:     os.Getenv("MAIL_FROM"),
			MailUserName: os.Getenv("MAIL_USERNAME"),
		},
		S3: settings.S3Settings{
			AwsAccessKeyID:     os.Getenv("AWS_ACCESS_KEY_ID"),
			AwsSecretAccessKey: os.Getenv("AWS_SECRET_ACCESS_KEY"),
			AwsRegion:          os.Getenv("AWS_REGION"),
			AwsS3Bucket:        os.Getenv("AWS_S3_BUCKET"),
		},
		Mautic: settings.MauticSettings{
			Url:      os.Getenv("MAUTIC_URL"),
			Username: os.Getenv("MAUTIC_USERNAME"),
			Password: os.Getenv("MAUTIC_PASSWORD"),
		},
		DinosUrl:         os.Getenv("DINOS_URL"),
		AIModel:          os.Getenv("AI_MODEL"),
		AIApiKey:         os.Getenv("AI_API_KEY"),
		AIUrl:            os.Getenv("AI_URL"),
		MaxToken:         getIntEnv("MAX_TOKEN", 1000),
		Temperature:      getFloatEnv(os.Getenv("TEMPERATURE"), 1.0),
	}
}

func getIntEnv(key string, defaultValue int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		return defaultValue
	}
	return value
}

func getFloatEnv(key string, defaultValue float32) float32 {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.ParseFloat(valueStr, 32)
	if err != nil {
		return defaultValue
	}

	return float32(value)
}

func ConvertToDuration(durationStr string) *time.Duration {
	// Nếu chuỗi trống, trả về nil
	if durationStr == "" {
		return nil
	}

	// Cố gắng chuyển chuỗi thành time.Duration
	parsedDuration, err := time.ParseDuration(durationStr)
	if err != nil {
		// Nếu có lỗi, log lỗi và trả về nil
		log.Printf("Invalid duration format '%s', using nil: %v", durationStr, err)
		return nil
	}

	// Nếu không có lỗi, trả về con trỏ đến thời gian đã chuyển đổi
	return &parsedDuration
}
