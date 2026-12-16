package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckAccess(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "f54889f1a495bc025dbd/:param/:param2/f54889f1a495bc025dbd"
	const query = `SELECT
	COUNT(accessid) AS result
	FROM access a
	RIGHT JOIN ref_access ra ON a.ref_accessid = ra.ref_accessid AND ra.access = ? and a.employeeid = ?`
	var values = []any{}
	var wildcards = []bool{false, false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
