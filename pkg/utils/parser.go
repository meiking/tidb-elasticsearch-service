package utils

import (
	"errors"
	"strings"
)

func ExtractDBAndTable(input string) (dbName, tableName string, err error) {
	trimmedInput := strings.TrimSpace(input)
	if trimmedInput == "" {
		return "", "", errors.New("index format cannot be empty (required: `db`.`table` or db.table)")
	}

	parts := strings.Split(trimmedInput, ".")
	if len(parts) == 2 {
		goto FINAL
	}

	parts = strings.Split(trimmedInput, "`.`")
	if len(parts) == 2 {
		goto FINAL
	}

	parts = strings.Split(trimmedInput, "`.")
	if len(parts) == 2 {
		goto FINAL
	}

	parts = strings.Split(trimmedInput, ".`")
	if len(parts) == 2 {
		goto FINAL
	}

	return "", "", errors.New("invalid index format (required: `db`.`table` or db.table)")

FINAL:
	dbName = strings.Trim(parts[0], "` ")
	tableName = strings.Trim(parts[1], "` ")

	if dbName == "" || tableName == "" {
		return "", "", errors.New("database name or table name cannot be empty")
	}

	return dbName, tableName, nil
}
