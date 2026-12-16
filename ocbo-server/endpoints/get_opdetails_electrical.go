package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetOPDetailsElectrical(engine *gin.Engine, db *sql.DB) {
	var result, result2, result3, result4, result5, result6 string
	const method = "get"
	// const name = "get-opdetails-electrical"
	const endpoint = "533b63af79c27bb782f3/:param/533b63af79c27bb782f3"
	const query = `SELECT 
		IFNULL(e.locationofinstallation, '') AS result, 
		IFNULL(re.occupancyoruse, '') AS result2, 
		IFNULL(em.employeename, '') AS result3, 
		IFNULL(o.amount, '') AS result4, 
		IFNULL(o.opDate, '') AS result5, 
		IFNULL(e.electricalid, 0) AS result6 
		FROM electrical e 
		LEFT JOIN electrical_orderofpayment_new o ON e.electricalid = o.electricalid 
		LEFT JOIN ref_elec_occupancy re ON e.ref_elec_occupancyid = re.ref_elec_occupancyid 
		LEFT JOIN employee em ON o.assessedbyid = em.employeeid 
		WHERE e.electricalNo = ?`
	var value = []any{}
	var wildcards = []bool{false, false, false, false, false, false}
	var outputs = []string{"result", "result2", "result3", "result4", "result5", "result6"}
	var targets = []any{&result, &result2, &result3, &result4, &result5, &result6}

	functions.CreateApi(method, endpoint, query, value, wildcards, outputs, targets, engine, db)
}
