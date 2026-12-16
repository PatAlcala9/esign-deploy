package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetListClients(engine *gin.Engine, db *sql.DB) {
// 	var result, result2, result3, result4 string
// 	const method = "get"
// 	const endpoint = "get-list-clients/:param/:param2/fetch-data"
// 	const query = `SELECT 
// 	IFNULL(IF(firstName = '', lastName, CONCAT(firstName, ' ', IF(middleInitial = '', lastName, CONCAT(middleInitial, '. ', lastName)))), '') AS result, 
// 	IFNULL(address, '') AS result2, 
// 	IFNULL(lastName, '') AS result3, 
// 	IFNULL(firstName, '') AS result4 
// 	FROM customer 
// 	WHERE (lastName LIKE ? OR firstName LIKE ?)`
// 	var value = []any{}
// 	var wildcards = []bool{true, true}
// 	var outputs = []string{"result", "result2", "result3", "result4"}
// 	var targets = []any{&result, &result2, &result3, &result4}

// 	functions.CreateApi(method, endpoint, query, value, wildcards, outputs, targets, engine, db)
// }
