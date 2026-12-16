package functions

import (
	"fmt"
)

func CreateConnection(host string, port string, user string, password string, database string) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", user, password, host, port, database)
}
