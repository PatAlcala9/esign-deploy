package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetSignedDateAssessedElectrical(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "get-signeddateassessed-electrical/:param/fetch-data"
	const endpoint = "59eb416ec6d3ac517333/:param/59eb416ec6d3ac517333"
	const query = `SELECT 
	IFNULL(txndate, '') AS result 
	FROM electricaldocflowtxn 
	WHERE electricalid = ? AND remarks = "FOR ELECTRICAL ORDER OF PAYMENT APPROVAL"`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
