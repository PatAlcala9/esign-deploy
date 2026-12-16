package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetTotalAmountElectrical(engine *gin.Engine, db *sql.DB) {
// 	var result string
// 	const endpoint = "get-totalamount-electrical/:param/fetch-data"
// 	const query = `SELECT 
// 	IFNULL(SUM(amount), 0) AS result 
// 	FROM electrical_orderofpayment_new 
// 	WHERE electricalid = (SELECT electricalid FROM electrical WHERE electricalNo = ?)`
// 	var values = []any{}
// 	var wildcards = []bool{false}
// 	var outputs = []string{"result"}
// 	var targets = []any{&result}

// 	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
// }
