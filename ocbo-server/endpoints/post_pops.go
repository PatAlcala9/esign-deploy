package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func PostPops(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "post-pops"
	const endpoint = "4cd315b87a-dd1854c8df"
	const purpose = "Posting on POPS"
	const query = `INSERT INTO orderpaydetail 
	(OrderPayId, OPRefId, OPSysId, OPDate, AcctRefId, AcctFullName, AcctAddress, AccountCode, AmountBasic, OPPostedBy, OPPostDate, OfficeCode, Amt_GFLGU, Amt_GFDPWH, Amt_TFBO, TranRefId) VALUES 
	(NULL, ?, 'IIPS', ?, ?, ?, ?, ?, ?, ?, ?, 8751, ?, ?, ?, ?)`
	const datacount = 13
	var types = []string{"int", "string", "string", "string", "string", "string", "string", "string", "string", "string", "string", "string", "string"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
