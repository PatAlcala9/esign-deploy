package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetIdByApplicationOccupancy(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "1f2977b2ed8e267ab533/:param/1f2977b2ed8e267ab533"
	const query = `SELECT 
	IFNULL(occupancyid, 0) AS result 
	FROM occupancy 
	WHERE controlNo = ?`
	var value = []any{1}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
}
