package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetPassword(engine *gin.Engine, db *sql.DB) {
	var result string
	const name = "get-password"
	const endpoint = "49dd42b9454f27280be0/:param/49dd42b9454f27280be0"
	const query = `SELECT 
	IFNULL(password, '') AS result 
	FROM esign 
	WHERE employeeid = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
