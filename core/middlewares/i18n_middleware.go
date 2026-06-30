package middlewares

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
	"sync"
)

var (
	bundle *i18n.Bundle
	once   sync.Once
)

// InitI18nBundle khởi tạo bundle chỉ một lần
func InitI18nBundle() {
	once.Do(func() {
		bundle = i18n.NewBundle(language.English)
		bundle.RegisterUnmarshalFunc("json", json.Unmarshal)

		// Load ngôn ngữ
		bundle.MustLoadMessageFile("storage/lang/en.json")
		bundle.MustLoadMessageFile("storage/lang/vi.json")
	})
}

// I18nMiddleware middleware cho i18n
func I18nMiddleware() gin.HandlerFunc {
	InitI18nBundle()

	return func(c *gin.Context) {
		lang := c.Query("lang") // Lấy ngôn ngữ từ query string
		if lang == "" {
			lang = "en" // Mặc định là tiếng Anh
		}

		localizer := i18n.NewLocalizer(bundle, lang)
		c.Set("localizer", localizer)
		c.Next()
	}
}
