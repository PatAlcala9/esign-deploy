package loaders

import (
	"github.com/gin-gonic/gin"
)

func LoadStatics(router *gin.Engine) {
	router.StaticFile("/", "static/index.html")
	router.StaticFile("/esign.webp", "static/esign.webp")
	router.StaticFile("/favicon.ico", "static/favicon.ico")
}
