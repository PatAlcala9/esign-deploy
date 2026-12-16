package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetListOPRePrintingMechanical(engine *gin.Engine, db *sql.DB) {
	var result, result2 string
	const method = "get"
	// const endpoint = "get-listopreprinting-mechanical"
	const endpoint = "e47591599e22f3ca9864"
	const query = `SELECT DISTINCT IFNULL(m.mechApplicationNo, '') AS result, IF(c.firstName IS NULL OR c.firstName = '', c.lastName, CONCAT(c.firstName, ' ', IF(c.middleInitial IS NULL OR c.middleInitial = '', '', CONCAT(c.middleInitial, '. ')), c.lastName) ) AS result2
	FROM mechanical m JOIN customer c ON m.customerid = c.customerid JOIN mechanicaldocflowtxn md ON m.mechanicalid = md.mechanicalid LEFT JOIN esign_transactions et ON m.mechApplicationNo = et.referenceNo JOIN (SELECT mechanicalid, MAX(mechanicaldocflowtxnid) AS latest_mechanicaldocflowtxnid FROM mechanicaldocflowtxn GROUP BY mechanicalid) latest_doc ON md.mechanicalid = latest_doc.mechanicalid AND md.mechanicaldocflowtxnid = latest_doc.latest_mechanicaldocflowtxnid
	WHERE remarks = ? AND is_approve = 0 ORDER BY m.mechApplicationNo ASC`
	var value = []any{"FOR MECHANICAL OFFICIAL RECEIPT VALIDATION"}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2"}
	var targets = []any{&result, &result2}

	functions.CreateApi(method, endpoint, query, value, wildcards, outputs, targets, engine, db)
}
