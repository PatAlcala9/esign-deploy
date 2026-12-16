package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckDocflowPrintingElectrical(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "check-docflowprinting-electrical/:param/:param2/fetch-data"
	const endpoint = "d12ee69c9b3488317dea/:param/:param2/d12ee69c9b3488317dea"
	const query = `SELECT 
	is_approve AS result 
	FROM electricaldocflowtxn 
	WHERE electricalid = (SELECT electricalid FROM electrical WHERE electricalNo = ?) and remarks = ?`
	var values = []any{}
	var wildcards = []bool{false, false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)

}
