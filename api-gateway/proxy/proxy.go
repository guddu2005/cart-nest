package proxy

import (
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

func CreateProxy(target string) gin.HandlerFunc {

	targetURL, err := url.Parse(target)
	if err != nil {
		panic(err)
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	return func(c *gin.Context) {

		c.Request.URL.Path = strings.TrimPrefix(
			c.Request.URL.Path,
			"/api/auth",
		)

		proxy.ServeHTTP(c.Writer, c.Request)
	}
}