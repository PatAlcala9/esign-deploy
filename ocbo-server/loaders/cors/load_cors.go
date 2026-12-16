package loaders

import (
	ocbo_configs "ocbo-server/configs"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func corsConfig(env string) cors.Config {
	switch env {
	case "dev":
		return cors.Config{
			AllowOrigins:     ocbo_configs.OriginsDev,
			AllowMethods:     ocbo_configs.Methods,
			AllowHeaders:     ocbo_configs.Headers,
			ExposeHeaders:    ocbo_configs.Expose,
			AllowCredentials: ocbo_configs.Credentials,
			MaxAge:           ocbo_configs.MaxAge,
		}

	case "prod":
		return cors.Config{
			AllowOrigins:     ocbo_configs.OriginsProd,
			AllowMethods:     ocbo_configs.Methods,
			AllowHeaders:     ocbo_configs.Headers,
			ExposeHeaders:    ocbo_configs.Expose,
			AllowCredentials: ocbo_configs.Credentials,
			MaxAge:           ocbo_configs.MaxAge,
		}

	default:
		return cors.DefaultConfig()
	}
}

func LoadCors(engine *gin.Engine, env string) {
	engine.Use(cors.New(corsConfig(env)))
}
