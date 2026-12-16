package functions

import (
	"database/sql"
	"net/http"
	loaders "ocbo-server/loaders/shield"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func CreateApiMultiQuery(method string, endpoint string, query []string, value []any, wildcards []bool, outputs []string, targets []any, router *gin.Engine, db *sql.DB) {
	if strings.ToUpper(method) == "GET" {
		var queryResult string
		router.GET("/api/"+endpoint, func(c *gin.Context) {
			loaders.LoadHeaderShield(c)

			param := c.Param("param")
			param2 := c.Param("param2")
			param3 := c.Param("param3")
			param4 := c.Param("param4")

			var results *sql.Rows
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
				err = db.QueryRow(query[0], queryParams...).Scan(&queryResult)
			} else {
				err = db.QueryRow(query[0], value...).Scan(&queryResult)
			}
			if err != nil {
				c.AbortWithError(http.StatusBadRequest, err)
				c.String(http.StatusBadRequest, err.Error())
				return
			}
			defer results.Close()

			if len(queryParams) > 0 {
				results, err = db.Query(query[0], queryParams...)
			} else {
				results, err = db.Query(query[0], value...)
			}
			if err != nil {
				c.AbortWithError(http.StatusBadRequest, err)
				c.String(http.StatusBadRequest, err.Error())
				return
			}
			defer results.Close()

			resultSlices := make([][]any, len(outputs))
			for i := range resultSlices {
				resultSlices[i] = []any{}
			}

			for results.Next() {
				err = results.Scan(targets...)
				if err != nil {
					c.AbortWithError(http.StatusBadRequest, err)
					c.String(http.StatusBadRequest, err.Error())
					return
				}

				for i := range targets {
					val := reflect.ValueOf(targets[i]).Elem()
					resultSlices[i] = append(resultSlices[i], val.Interface())
				}
			}

			output := gin.H{}
			for i, name := range outputs {
				output[name] = resultSlices[i]
			}

			c.JSON(http.StatusOK, output)
		})
	}
}
