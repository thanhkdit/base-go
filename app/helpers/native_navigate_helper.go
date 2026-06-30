package helpers

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/mssola/user_agent"
	"net/http"
	"net/url"
	"strings"
)

const (
	Scheme          = "tingx"
	Package         = "com.dinos.tingx"
	zaloDeepLinkApp = "https://zalo.me/s/707424167235802775/?env=TESTING&version=87"
	fallbackURL     = "https://www.tingx.vn"
	nativeLink      = "https://native.tingx.vn"
	fallbackInstall = "https://be-dev.tingx.vn/install"
)

func NavigateToZaloPlatformApp(c *gin.Context, path string) {
	fullPath := zaloDeepLinkApp + "&redirect=navigate" + path
	c.Redirect(http.StatusFound, fullPath)
}

func NavigateToPlatformApp(c *gin.Context, path string) {
	userAgentStr := c.GetHeader("User-Agent")
	ua := user_agent.New(userAgentStr)
	uaStr := strings.ToLower(ua.UA())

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

	platform := DetectPlatform(uaStr)
	platformLower := strings.ToLower(platform)

	if strings.Contains(platformLower, "android") {
		NavigateToAndroid(c, path)
		return
	}

	if strings.Contains(platformLower, "ios") {
		NavigateToIos(c, path)
		return
	}
}

func NavigateToAndroid(c *gin.Context, path string) {
	u, _ := url.Parse(nativeLink)

	referrerRaw := fmt.Sprintf("path=%s", path)
	referrerEncoded := url.QueryEscape(referrerRaw)

	fullUrlFallBack := fallbackInstall + "?referrer=" + referrerEncoded

	q := c.Request.URL.Query()
	q.Set("path", path)
	q.Set("os", "android")
	q.Set("scheme", Scheme)
	q.Set("package", Package)
	q.Set("fallback", fullUrlFallBack)

	u.RawQuery = q.Encode()
	fullURL := u.String()

	c.Redirect(http.StatusFound, fullURL)
	return
}

func NavigateToIos(c *gin.Context, path string) {
	u, _ := url.Parse(nativeLink)

	q := c.Request.URL.Query()
	q.Set("path", path)
	q.Set("os", "ios")

	u.RawQuery = q.Encode()
	fullURL := u.String()

	c.Redirect(http.StatusFound, fullURL)
	return
}
