package controllers

import (
	"context"
	firebase "firebase.google.com/go"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/mssola/user_agent"
	"go-base-api/app/configs"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/shared/requests"
	"go-base-api/global"
	"google.golang.org/api/option"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	iosInstallURL     = "https://apps.apple.com/us/app/tingx/id6741680572"
	androidInstallURL = "https://play.google.com/store/apps/details?id=com.dinos.tingx"
	fallbackURL       = "https://www.tingx.vn"
)

type SharedController struct {
}

func NewSharedController() *SharedController {
	return &SharedController{}
}

func (controller *SharedController) TrackingApp(c *gin.Context) {
	var input requests.TrackingAppRequest

	if err := c.ShouldBind(&input); err != nil {
		helpers.ResponseSuccess(c, "Bind request failed")
		return
	}

	// Get info device
	ip := c.ClientIP()
	userAgentStr := c.GetHeader("User-Agent")

	ua := user_agent.New(userAgentStr)
	uaStr := strings.ToLower(ua.UA())
	browserName, browserVersion := ua.Browser()

	osInfo := ua.OSInfo()
	osName := osInfo.Name
	osVersion := osInfo.Version

	device := "Desktop"
	if ua.Mobile() {
		device = "Mobile"
	} else if ua.Bot() {
		device = "Bot"
	}

	if device != "Mobile" {
		c.Redirect(http.StatusFound, fallbackURL)
		return
	}

	platform := helpers.DetectPlatform(uaStr)

	opt := option.WithCredentialsFile(configs.FirebasePrivateKeysDirectory)
	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		log.Fatalf("error initializing Firebase Admin SDK: %v", err)
	}

	global.FirebaseApp = app

	trackingData := map[string]interface{}{
		"ip":              ip,
		"user_agent":      userAgentStr,
		"os":              osName,
		"os_version":      osVersion,
		"browser":         browserName,
		"browser_version": browserVersion,
		"device_type":     device,
		"device_platform": platform,
		"utm_source":      input.UtmSource,
		"utm_medium":      input.UtmMedium,
		"utm_campaign":    input.UtmCampaign,
		"utm_content":     input.UtmContent,
		"utm_term":        input.UtmTerm,
		"fbclid":          input.Fbclid,
		"gclid":           input.Gclid,
		"wbraid":          input.Wbraid,
		"gbraid":          input.Gbraid,
		"ttclid":          input.Ttclid,
		"status":          0,
		"unique_id":       "",
	}

	go func(data map[string]interface{}) {
		referrer := c.Query("referrer")
		data["referrer"] = referrer
		data["created_at"] = time.Now().Unix()

		if err := helpers.SaveTrackingData(data); err != nil {
			log.Println("Save tracking error:", err)
		}
	}(trackingData)

	platformLower := strings.ToLower(platform)

	if strings.Contains(platformLower, "ios") {
		c.Redirect(http.StatusFound, iosInstallURL)
		return
	}

	if strings.Contains(platformLower, "android") {
		referrer := c.Query("referrer")

		if referrer == "" {
			path := c.Query("path")

			var referrerRaw string
			if path != "" {
				referrerRaw = fmt.Sprintf("path=%s", path)
			}

			referrer = url.QueryEscape(referrerRaw)
		}

		trackingData["referrer"] = referrer

		u, err := url.Parse(androidInstallURL)
		if err != nil {
			c.Redirect(http.StatusFound, fallbackURL)
			return
		}

		q := u.Query()
		q.Set("referrer", referrer)
		u.RawQuery = q.Encode()

		c.Redirect(http.StatusFound, u.String())
		return
	}

	c.Redirect(http.StatusFound, fallbackURL)

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
	})
}

func (controller *SharedController) TrackingNativeApp(c *gin.Context) {
	c.Status(http.StatusOK)
}

func (controller *SharedController) OpenNativeApp(c *gin.Context) {
	path := c.Param("path")
	isOpenIOS := c.Query("isOpenIOS")

	if isOpenIOS == "true" {
		c.Status(http.StatusNoContent)
		return
	}

	helpers.NavigateToPlatformApp(c, path)
	return
}

func (controller *SharedController) TrackingNativeZma(c *gin.Context) {
	path := c.Param("path")
	helpers.NavigateToZaloPlatformApp(c, path)

	c.Redirect(http.StatusFound, fallbackURL)
}
