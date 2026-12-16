package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetApplicationByIdBuilding(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "get-applicationbyid-building/:param/fetch-data"
	const query = `SELECT 
	IFNULL(applicationNo, '') AS result 
	FROM receiving 
	WHERE receivingid = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
