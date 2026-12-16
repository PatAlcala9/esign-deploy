package functions

import (
	"fmt"
	"ocbo-server/connection"
)

func GetConnectionStrings(env string) (string, string, error) {
	switch env {
	case "dev":
		connStr := connection.ConnectionString()
		connStrPops := connection.ConnectionStringPops()
		return connStr, connStrPops, nil
	case "prod":
		connStr := connection.ConnectionStringServer()
		connStrPops := connection.ConnectionStringPopsServer()
		return connStr, connStrPops, nil
	default:
		return "", "", fmt.Errorf("unknown environment: %s", env)
	}
}
