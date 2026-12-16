package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetSignedDateAssessedOccupancy(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "get-signeddateassessed-occupancy/:param/fetch-data"
	const endpoint = "bfa5c727a91d85cd2d62/:param/bfa5c727a91d85cd2d62"
	const query = `SELECT 
	IFNULL(txndate, '') AS result 
	FROM occupancydocflowtxn 
	WHERE occupancyreceivingid = ? AND remarks = "FOR OCCUPANCY RECOMMENDING APPROVAL"`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
