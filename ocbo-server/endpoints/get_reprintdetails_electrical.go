package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetReprintDetailsElectrical(engine *gin.Engine, db *sql.DB) {
	var result, result2, result3, result4, result5, result6, result7, result8 string
	// const endpoint = "get-reprintdetails-electrical/:param/fetch-data"
	const endpoint = "2661e689e5e4bdd3bd15/:param/2661e689e5e4bdd3bd15"
	const query = `SELECT DISTINCT 
	IFNULL(el.electricalNo, '') AS result, 
	IFNULL(op.opDate, '') AS result2, 
	IFNULL(el.locationofinstallation, '') AS result3, 
	IFNULL(occ.occupancy, '') AS result4, 
	IFNULL(u.occupancyoruse, '') AS result5, 
	IFNULL(el.noofUnits, '') AS result6, 
	IFNULL(e.employeename, '') AS result7, 
	IF(cu.firstName IS NULL OR cu.firstName = '', cu.lastName, CONCAT(cu.firstName, ' ', IF(cu.middleInitial IS NULL OR cu.middleInitial = '', '', CONCAT(cu.middleInitial, '. ')), cu.lastName) ) AS result8 
	FROM electrical el 
	JOIN customer cu ON el.customerid = cu.customerid 
	JOIN electrical_orderofpayment_new op ON el.electricalid = op.electricalid 
	JOIN ref_elec_occupancy u ON el.ref_elec_occupancyid = u.ref_elec_occupancyid 
	LEFT JOIN ref_occupancy occ ON u.ref_occupancyid = occ.ref_occupancyid 
	JOIN employee e ON op.assessedbyid = e.employeeid 
	WHERE op.is_approve = 1 AND op.for_approval = 1 AND is_paid = 0 AND el.electricalid = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2", "result3", "result4", "result5", "result6", "result7", "result8"}
	var targets = []any{&result, &result2, &result3, &result4, &result5, &result6, &result7, &result8}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
