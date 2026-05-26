// Copyright 2012 James Cooper. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package gorp

import (
	"reflect"
)

// Implementation of Dialect for Oracle databases.
type OracleDialect struct{}

func (d OracleDialect) QuerySuffix() string { _ = "STUB: not implemented"; return "" }

func (d OracleDialect) CreateIndexSuffix() string { _ = "STUB: not implemented"; return "" }

func (d OracleDialect) DropIndexSuffix() string { _ = "STUB: not implemented"; return "" }

func (d OracleDialect) ToSqlType(val reflect.Type, maxsize int, isAutoIncr bool) string {
	_ = "STUB: not implemented"
	return ""
}

// Returns empty string
func (d OracleDialect) AutoIncrStr() string { _ = "STUB: not implemented"; return "" }

func (d OracleDialect) AutoIncrBindValue() string { _ = "STUB: not implemented"; return "" }

func (d OracleDialect) AutoIncrInsertSuffix(col *ColumnMap) string {
	_ = "STUB: not implemented"

	// Returns suffix
	return ""
}

func (d OracleDialect) CreateTableSuffix() string { _ = "STUB: not implemented"; return "" }

func (d OracleDialect) TruncateClause() string {
	_ = "STUB: not implemented"

	// Returns "$(i+1)"
	return ""
}

func (d OracleDialect) BindVar(i int) string { _ = "STUB: not implemented"; return "" }

// After executing the insert uses the ColMap IdQuery to get the generated id
func (d OracleDialect) InsertQueryToTarget(exec SqlExecutor, insertSql, idSql string, target interface{}, params ...interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (d OracleDialect) QuoteField(f string) string { _ = "STUB: not implemented"; return "" }

func (d OracleDialect) QuotedTableForQuery(schema string, table string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d OracleDialect) IfSchemaNotExists(command, schema string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d OracleDialect) IfTableExists(command, schema, table string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d OracleDialect) IfTableNotExists(command, schema, table string) string {
	_ = "STUB: not implemented"
	return ""
}
