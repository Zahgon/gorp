// Copyright 2012 James Cooper. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package gorp

import (
	"reflect"
)

type SnowflakeDialect struct {
	suffix          string
	LowercaseFields bool
}

func (d SnowflakeDialect) QuerySuffix() string { _ = "STUB: not implemented"; return "" }

func (d SnowflakeDialect) ToSqlType(val reflect.Type, maxsize int, isAutoIncr bool) string {
	_ = "STUB: not implemented"
	return ""
}

// Returns empty string
func (d SnowflakeDialect) AutoIncrStr() string { _ = "STUB: not implemented"; return "" }

func (d SnowflakeDialect) AutoIncrBindValue() string { _ = "STUB: not implemented"; return "" }

func (d SnowflakeDialect) AutoIncrInsertSuffix(col *ColumnMap) string {
	_ = "STUB: not implemented"

	// Returns suffix
	return ""
}

func (d SnowflakeDialect) CreateTableSuffix() string { _ = "STUB: not implemented"; return "" }

func (d SnowflakeDialect) CreateIndexSuffix() string { _ = "STUB: not implemented"; return "" }

func (d SnowflakeDialect) DropIndexSuffix() string { _ = "STUB: not implemented"; return "" }

func (d SnowflakeDialect) TruncateClause() string {
	_ = "STUB: not implemented"

	// Returns "$(i+1)"
	return ""
}

func (d SnowflakeDialect) BindVar(i int) string { _ = "STUB: not implemented"; return "" }

func (d SnowflakeDialect) InsertAutoIncrToTarget(exec SqlExecutor, insertSql string, target interface{}, params ...interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (d SnowflakeDialect) QuoteField(f string) string { _ = "STUB: not implemented"; return "" }

func (d SnowflakeDialect) QuotedTableForQuery(schema string, table string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d SnowflakeDialect) IfSchemaNotExists(command, schema string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d SnowflakeDialect) IfTableExists(command, schema, table string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d SnowflakeDialect) IfTableNotExists(command, schema, table string) string {
	_ = "STUB: not implemented"
	return ""
}
