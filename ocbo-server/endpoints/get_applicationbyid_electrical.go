package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetApplicationByIdElectrical(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "get-applicationbyid-electrical/:param/fetch-data"
	const query = `SELECT 
	IFNULL(electricalNo, '') AS result 
	FROM electrical 
	WHERE electricalid = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
