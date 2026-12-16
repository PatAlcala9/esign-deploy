package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func VoidPops(engine *gin.Engine, db *sql.DB) {
	const method = "get"
	const endpoint = "pops/voidOP/:param/void-pops"
	const url = "https://gateway.davaocity.gov.ph/api/pops/voidOP.ashx?oprefid="

	functions.CreateApiUrl(method, endpoint, url, engine, db)
}
