package loaders

import (
	"ocbo-server/configs"
	"github.com/gin-gonic/gin"
)

func LoadHeaderShield(c *gin.Context) {
	c.Writer.Header().Set("X-XSS-Protection", configs.XSS_Protection)
	c.Writer.Header().Set("X-Content-Type-Options", configs.Content_Type_Options)
	c.Writer.Header().Set("X-DNS-Prefetch-Control", configs.DNS_Prefetch_Control)
	c.Writer.Header().Set("X-Frame-Options", configs.Frame_Options)
	c.Writer.Header().Set("X-Download-Options", configs.Download_Options)
	c.Writer.Header().Set("Referrer-Policy", configs.Referrer_Policy)
	c.Writer.Header().Set("X-Server", configs.Server)
}
