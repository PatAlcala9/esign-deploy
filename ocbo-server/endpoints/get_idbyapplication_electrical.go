package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetIdByApplicationElectrical(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "76cce54882da3d8015cf/:param/76cce54882da3d8015cf"
	const query = `SELECT 
	IFNULL(electricalid, 0) AS result 
	FROM electrical 
	WHERE electricalNo = ?`
	var value = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
}
