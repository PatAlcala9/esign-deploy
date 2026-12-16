package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetIdByApplicationBuilding(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "bbab4662f5d5054aa663/:param/bbab4662f5d5054aa663"
	const query = `SELECT 
	IFNULL(receivingid, '') AS result 
	FROM receiving 
	WHERE applicationNo = ?`
	var value = []any{1}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
}
