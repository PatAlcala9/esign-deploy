package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetPrintDetailsOccupancy(engine *gin.Engine, db *sql.DB) {
	var result, result2, result3, result4, result5, result6, result7, result8, result9, result10 string
	// const endpoint = "get-printdetails-occupancy/:param/fetch-data"
	const endpoint = "598e37a2d3ef520624c4/:param/598e37a2d3ef520624c4"
	const query = `SELECT DISTINCT 
	IFNULL(o.controlNo, '') AS result, 
	IFNULL(op.opDate, '') AS result2, 
	IFNULL(r.locationofconstruction, '') AS result3, 
	IFNULL(ro.occupancy, '') AS result4, 
	IFNULL(rot.occupancyType, '') AS result5, 
	IFNULL(o.noOfPermitsApplied, '') AS result6, 
	IFNULL(e.employeename, '') AS result7, 
	IF(cu.firstName IS NULL OR cu.firstName = '', cu.lastName, CONCAT(cu.firstName, ' ', IF(cu.middleInitial IS NULL OR cu.middleInitial = '', '', CONCAT(cu.middleInitial, '. ')), cu.lastName) ) AS result8, 
	IFNULL(op.numUnits, 0) AS result9, 
	IFNULL(o.totalFloorArea, 0) AS result10 
	FROM occupancy o 
	LEFT JOIN receiving r on o.bldgApplicationNo = r.applicationNo 
	JOIN occupancy_orderofpayment op ON o.occupancyid = op.occupancyid 
	JOIN ref_occupancy_type rot ON o.ref_occupancy_typeid = rot.ref_occupancy_typeid 
	JOIN ref_occupancy ro ON rot.ref_occupancyid = ro.ref_occupancyid 
	JOIN customer cu ON o.customerid = cu.customerid 
	JOIN employee e ON op.assessedbyid = e.employeeid 
	WHERE op.is_approve = 1 AND op.for_approval = 1 AND op.is_release = 0 AND is_paid = 0 AND popstransmitted = 0 AND o.occupancyid = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2", "result3", "result4", "result5", "result6", "result7", "result8", "result9", "result10"}
	var targets = []any{&result, &result2, &result3, &result4, &result5, &result6, &result7, &result8, &result9, &result10}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
