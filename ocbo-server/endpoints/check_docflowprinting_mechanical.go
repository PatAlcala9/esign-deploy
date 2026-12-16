package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckDocflowPrintingMechanical(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "check-docflowprinting-mechanical/:param/:param2/fetch-data"
	const endpoint = "c4023dbc59923126c646/:param/:param2/c4023dbc59923126c646"
	const query = `SELECT 
	is_approve AS result 
	FROM mechanicaldocflowtxn 
	WHERE mechanicalid = (SELECT mechanicalid FROM mechanical WHERE mechApplicationNo = ?) and remarks = ?`
	var values = []any{}
	var wildcards = []bool{false, false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)

}
