// Copyright 2012 James Cooper. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package gorp

import (
	"reflect"
)

// Implementation of Dialect for Microsoft SQL Server databases.
// Use gorp.SqlServerDialect{"2005"} for legacy datatypes.
// Tested with driver: github.com/denisenkom/go-mssqldb

type SqlServerDialect struct {

	// If set to "2005" legacy datatypes will be used
	Version string
}

func (d SqlServerDialect) ToSqlType(val reflect.Type, maxsize int, isAutoIncr bool) string {
	_ = "STUB: not implemented"
	return ""
}

// Returns auto_increment
func (d SqlServerDialect) AutoIncrStr() string { _ = "STUB: not implemented"; return "" }

// Empty string removes autoincrement columns from the INSERT statements.
func (d SqlServerDialect) AutoIncrBindValue() string { _ = "STUB: not implemented"; return "" }

func (d SqlServerDialect) AutoIncrInsertSuffix(col *ColumnMap) string {
	_ = "STUB: not implemented"
	return ""
}

func (d SqlServerDialect) CreateTableSuffix() string { _ = "STUB: not implemented"; return "" }

func (d SqlServerDialect) TruncateClause() string { _ = "STUB: not implemented"; return "" }

// Returns "?"
func (d SqlServerDialect) BindVar(i int) string { _ = "STUB: not implemented"; return "" }

func (d SqlServerDialect) InsertAutoIncr(exec SqlExecutor, insertSql string, params ...interface{}) (int64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d SqlServerDialect) QuoteField(f string) string { _ = "STUB: not implemented"; return "" }

func (d SqlServerDialect) QuotedTableForQuery(schema string, table string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d SqlServerDialect) QuerySuffix() string { _ = "STUB: not implemented"; return "" }

func (d SqlServerDialect) IfSchemaNotExists(command, schema string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d SqlServerDialect) IfTableExists(command, schema, table string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d SqlServerDialect) IfTableNotExists(command, schema, table string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d SqlServerDialect) CreateIndexSuffix() string { _ = "STUB: not implemented"; return "" }
func (d SqlServerDialect) DropIndexSuffix() string   { _ = "STUB: not implemented"; return "" }
