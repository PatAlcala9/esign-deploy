package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckOccupancy(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "check-occupancy/:param/fetch-data"
	const query = `SELECT 
	COUNT(occupancyid) AS result 
	FROM occupancy 
	WHERE controlNo = ?`
	var values = []any{}
	var wildcards = []bool{false}
var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
