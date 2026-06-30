package helpers

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"go-base-api/global"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"gorm.io/gorm"
)

func Translate(c *gin.Context, messageID string) string {
	localizer, _ := c.Get("localizer")
	l := localizer.(*i18n.Localizer)

	return l.MustLocalize(&i18n.LocalizeConfig{
		MessageID: messageID,
	})
}

func StructToMapInterface(obj interface{}) (map[string]interface{}, error) {
	// Chuyển đổi từ struct sang map

	dataBytes, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(dataBytes, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func StructToMapString(obj interface{}) (map[string]string, error) {
	// Chuyển đổi từ struct sang map
	dataBytes, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}

	var result map[string]string
	if err := json.Unmarshal(dataBytes, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// RandomDigit tạo mã OTP 6 số
func RandomDigit(value float64) (string, error) {
	var n uint64
	err := binary.Read(rand.Reader, binary.BigEndian, &n)
	if err != nil {
		return "", err
	}

	minValue := uint64(1 * (math.Pow(10, value-1)))
	maxValue := uint64(9 * (math.Pow(10, value-1)))

	// Giới hạn mã OTP từ 100000 đến 999999
	return strconv.FormatUint(n%maxValue+minValue, 10), nil
}

// ParseStringToDate Parse string to date.
func ParseStringToDate(input string) (time.Time, error) {
	const layout = "2006-01-02" // Định dạng ngày mà bạn mong đợi từ request
	return time.Parse(layout, input)
}

// TrimSlashes removes leading and trailing slashes from a string.
func TrimSlashes(input string) string {
	return strings.Trim(input, "/")
}

// GetIPAddress Get ip address of device request.
func GetIPAddress(c *gin.Context) string {
	ip := c.ClientIP() // Lấy địa chỉ IP của client
	return ip
}

func IsRecordNotFound(err error) bool {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return true
	}

	return false
}

func GenerateHMAC(data, key string) string {
	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte(data))

	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func DetectPlatform(userAgent string) string {
	ua := strings.ToLower(userAgent)

	switch {
	case strings.Contains(ua, "android"):
		return "Android"

	case strings.Contains(ua, "iphone"),
		strings.Contains(ua, "ipad"):
		return "IOS"

	case strings.Contains(ua, "windows"):
		return "Windows"

	case strings.Contains(ua, "macintosh"):
		return "MacOS"

	default:
		return "Unknown"
	}
}

func SaveTrackingData(trackingData map[string]interface{}) error {
	ctx := context.Background()

	_, _, err := global.FirestoreClient.
		Collection("tracking_events").
		Add(ctx, trackingData)

	return err
}

func EncodeToken(token string) string {
	return base64.StdEncoding.EncodeToString([]byte(token))
}


