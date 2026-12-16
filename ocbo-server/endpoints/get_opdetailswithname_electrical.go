package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetOPDetailsWithNameElectrical(engine *gin.Engine, db *sql.DB) {
	var result, result2, result3, result4, result5, result6, result7 string
	const method = "get"
	// const name = "get-opdetailswithname-electrical"
	const endpoint = "94e46bde0e2a857ed33a/:param/94e46bde0e2a857ed33a"
	const query = `SELECT 
	IFNULL(e.locationofinstallation, '') AS result, 
	IFNULL(re.occupancyoruse, '') AS result2, 
	IFNULL(em.employeename, '') AS result3, 
	IFNULL(o.amount, '') AS result4, 
	IFNULL(o.opDate, '') AS result5, 
	IFNULL(e.electricalid, 0) AS result6, 
  IF(c.firstName IS NULL OR c.firstName = '', c.lastName, CONCAT(c.firstName, ' ', IF(c.middleInitial IS NULL OR c.middleInitial = '', '', CONCAT(c.middleInitial, '. ')), c.lastName)) AS result7
	FROM electrical e 
	LEFT JOIN electrical_orderofpayment_new o ON e.electricalid = o.electricalid 
	LEFT JOIN ref_elec_occupancy re ON e.ref_elec_occupancyid = re.ref_elec_occupancyid 
	LEFT JOIN employee em ON o.assessedbyid = em.employeeid 
  LEFT JOIN customer c ON e.customerid = c.customerid
	WHERE e.electricalNo = ?`
	var value = []any{}
	var wildcards = []bool{false, false, false, false, false, false, false}
	var outputs = []string{"result", "result2", "result3", "result4", "result5", "result6", "result7"}
	var targets = []any{&result, &result2, &result3, &result4, &result5, &result6, &result7}

	functions.CreateApi(method, endpoint, query, value, wildcards, outputs, targets, engine, db)
}
