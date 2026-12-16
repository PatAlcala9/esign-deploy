package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetOpDataElectrical(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "get-opdata-electrical/:param/fetch-data"
		const endpoint = "8c72fe205d3cba3d417c/:param/8c72fe205d3cba3d417c"
	const query = `SELECT 
	IFNULL(CAST(CONCAT(electricalid, '-', assessedbyid, '-', reviewedbyid, '-', SUM(ref_bldgcomputationsheetid), '-', SUM(amount)) AS CHAR),'') AS result 
	FROM electrical_orderofpayment_new 
	WHERE electricalid = (SELECT electricalid FROM electrical WHERE electricalNo = ?) GROUP BY electrical_orderofpayment_newid;`
	var value = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
}
