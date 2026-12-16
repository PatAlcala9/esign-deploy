package functions

import (
	"database/sql"
	"fmt"
	loaders "ocbo-server/loaders/shield"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func RunQuery(query string, value []any, wildcards []bool, output []string, target []any, db *sql.DB) (string, error) {
	var result string
	var resultError error
	
	var c *gin.Context

	loaders.LoadHeaderShield(c)

	param := c.Param("param")
	param2 := c.Param("param2")
	param3 := c.Param("param3")
	param4 := c.Param("param4")

	var err error
	var queryParams []any
	if param != "" {
		if len(wildcards) > 0 && wildcards[0] {
			queryParams = append(queryParams, "%"+param+"%")
		} else {
			queryParams = append(queryParams, param)
		}
	}
	if param2 != "" {
		if len(wildcards) > 1 && wildcards[1] {
			queryParams = append(queryParams, "%"+param2+"%")
		} else {
			queryParams = append(queryParams, param2)
		}
	}
	if param3 != "" {
		if len(wildcards) > 2 && wildcards[2] {
			queryParams = append(queryParams, "%"+param3+"%")
		} else {
			queryParams = append(queryParams, param3)
		}
	}
	if param4 != "" {
		if len(wildcards) > 3 && wildcards[3] {
			queryParams = append(queryParams, "%"+param4+"%")
		} else {
			queryParams = append(queryParams, param4)
		}
	}

	if len(queryParams) > 0 {
		err = db.QueryRow(query, queryParams...).Scan(target...)
	} else {
		err = db.QueryRow(query, value...).Scan(target...)
	}
	
	if err != nil {
		resultError = err
	} else {
	  result = fmt.Sprintf("%v", target[0])
	}
		
	return result, resultError
}
