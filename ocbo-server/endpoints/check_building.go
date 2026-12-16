package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckBuilding(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "check-building/:param/fetch-data"
	const endpoint = "64c865b30db7f100e693/:param/64c865b30db7f100e693"
	const query = `SELECT 
	COUNT(receivingid) AS result 
	FROM receiving 
	WHERE applicationNo = ?`
	var values = []any{}
	var wildcards = []bool{false}
var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
