package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetIdByApplicationMechanical(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "112305fae2fb0443d595/:param/112305fae2fb0443d595"
	const query = `SELECT 
	IFNULL(mechanicalid, 0) AS result 
	FROM mechanical 
	WHERE mechApplicationNo = ?`
	var value = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
}
