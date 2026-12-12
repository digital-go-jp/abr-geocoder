package duckdb

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"

	duckdbdriver "github.com/duckdb/duckdb-go/v2"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/util"
)

// EditDistanceFunc is the SQL function that returns util.EditDistance of its two arguments.
// DuckDB's own editdist3 gives every character the same cost.
const EditDistanceFunc = "abrg_editdist"

// editDistanceUDF is EditDistanceFunc as DuckDB registers it.
type editDistanceUDF struct {
	varchar, integer duckdbdriver.TypeInfo
}

func (u editDistanceUDF) Config() duckdbdriver.ScalarFuncConfig {
	return duckdbdriver.ScalarFuncConfig{
		InputTypeInfos: []duckdbdriver.TypeInfo{u.varchar, u.varchar},
		ResultTypeInfo: u.integer,
	}
}

func (editDistanceUDF) Executor() duckdbdriver.ScalarFuncExecutor {
	return duckdbdriver.ScalarFuncExecutor{
		RowExecutor: func(values []driver.Value) (any, error) {
			if values[0] == nil || values[1] == nil {
				return nil, nil
			}
			return int32(util.EditDistance(values[0].(string), values[1].(string))), nil
		},
	}
}

// registerEditDistance makes EditDistanceFunc available to every connection of db.
func registerEditDistance(db *sql.DB) error {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("failed to get connection: %w", err)
	}
	defer func() { _ = conn.Close() }()

	varchar, err := duckdbdriver.NewTypeInfo(duckdbdriver.TYPE_VARCHAR)
	if err != nil {
		return fmt.Errorf("failed to get the VARCHAR type: %w", err)
	}
	integer, err := duckdbdriver.NewTypeInfo(duckdbdriver.TYPE_INTEGER)
	if err != nil {
		return fmt.Errorf("failed to get the INTEGER type: %w", err)
	}

	if err := duckdbdriver.RegisterScalarUDF(conn, EditDistanceFunc, editDistanceUDF{varchar: varchar, integer: integer}); err != nil {
		return fmt.Errorf("failed to register %s: %w", EditDistanceFunc, err)
	}
	return nil
}
