package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetProgressFlow(engine *gin.Engine, db *sql.DB) {
	var result, result2 string
	// const endpoint = "get-printdetails-occupancy/:param/fetch-data"
	const endpoint = "e844c17c7856dda799fe/:param/e844c17c7856dda799fe"
	const query = `SELECT 
	IFNULL(b.progressflow, '') AS result, 
	IFNULL(a.action, '') AS result2 
	FROM progressflow a, ref_progressflow b 
	WHERE a.ref_progressflowid = b.ref_progressflowid AND b.ref_progressflowid <> 1 AND b.ref_progressflowid <> 10 AND b.ref_progressflowid <> 9 AND b.ref_progressflowid <> 2 AND b.ref_progressflowid <> 15 AND a.bldgApplicationNo = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2"}
	var targets = []any{&result, &result2}

	functions.CreateApi("get", endpoint, query, values, wildcards, outputs, targets, engine, db)
}
