package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetListOPPrintingBuilding(engine *gin.Engine, db *sql.DB) {
// 	var result, result2 string
// 	const method = "get"
// 	// const endpoint = "get-listopprinting-building"
// 	const endpoint = "fd07a63e41d623e9eeac"
// 	const query = `SELECT IFNULL(r.applicationNo, '') AS result, IF(c.firstName IS NULL OR c.firstName = '', c.lastName, CONCAT(c.firstName, ' ', IF(c.middleInitial IS NULL OR c.middleInitial = '', '', CONCAT(c.middleInitial, '. ')), c.lastName) ) AS result2
// 	FROM receiving r JOIN customer c ON r.customerid = c.customerid JOIN ref_occupancy_type rot ON r.ref_occupancy_typeid = rot.ref_occupancy_typeid JOIN ref_occupancy ro ON rot.ref_occupancyid = ro.ref_occupancyid JOIN docflowtxn d ON r.receivingid = d.receivingid
// 	WHERE d.remarks = ? AND d.is_approve = 0 ORDER BY r.applicationNo ASC LIMIT 10`
// 	var value = []any{"FOR ORDER OF PAYMENT PRINT"}
// 	var wildcards = []bool{false}
// 	var outputs = []string{"result", "result2"}
// 	var targets = []any{&result, &result2}

// 	functions.CreateApi(method, endpoint, query, value, wildcards, outputs, targets, engine, db)
// }
