package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetApplicationByIdOccupancy(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "get-applicationbyid-occupancy/:param/fetch-data"
	const query = `SELECT 
	IFNULL(controlNo, '') AS result 
	FROM occupancy 
	WHERE occupancyid = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
