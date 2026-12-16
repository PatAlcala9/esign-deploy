package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckStatusPops(engine *gin.Engine, db *sql.DB) {
	const method = "get"
	const endpoint = "pops/statusOP/:param/check-status-pops"
	const url = "https://gateway.davaocity.gov.ph/api/pops/statusOP.ashx?oprefid="

	functions.CreateApiUrl(method, endpoint, url, engine, db)
}
