package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"
	// "os"

	"github.com/gin-gonic/gin"
)

func GetNtcData(engine *gin.Engine, db *sql.DB) {
  var result, result2, result3, result4 string

	const endpoint = "038b98f67ac3356a46f6/:param/038b98f67ac3356a46f6"
	const query = `SELECT 
	IF(c.firstName IS NULL OR c.firstName = '', c.lastName, CONCAT(UPPER(c.firstName), ' ', IF(c.middleInitial IS NULL OR c.middleInitial = '', '', CONCAT(UPPER(c.middleInitial), '. ')), c.lastName) ) AS result, 
	IFNULL(c.address, '') AS result2, 
	IFNULL(ro.ref_occupancyid, '') AS result3, 
	IFNULL(r.locationofconstruction, '') AS result4 
	FROM receiving r 
	LEFT JOIN ref_occupancy_type ro ON r.ref_occupancy_typeid = ro.ref_occupancy_typeid 
	LEFT JOIN customer c ON r.customerid = c.customerid 
	WHERE r.applicationNo = ?`
	var value = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2", "result3", "result4"}
	var targets = []any{&result, &result2, &result3, &result4}
  
	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
}