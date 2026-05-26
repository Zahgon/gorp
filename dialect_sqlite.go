// Copyright 2012 James Cooper. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package gorp

import (
	"reflect"
)

type SqliteDialect struct {
	suffix string
}

func (d SqliteDialect) QuerySuffix() string { _ = "STUB: not implemented"; return "" }

func (d SqliteDialect) ToSqlType(val reflect.Type, maxsize int, isAutoIncr bool) string {
	_ = "STUB: not implemented"
	return ""
}

// Returns autoincrement
func (d SqliteDialect) AutoIncrStr() string { _ = "STUB: not implemented"; return "" }

func (d SqliteDialect) AutoIncrBindValue() string { _ = "STUB: not implemented"; return "" }

func (d SqliteDialect) AutoIncrInsertSuffix(col *ColumnMap) string {
	_ = "STUB: not implemented"

	// Returns suffix
	return ""
}

func (d SqliteDialect) CreateTableSuffix() string { _ = "STUB: not implemented"; return "" }

func (d SqliteDialect) CreateIndexSuffix() string { _ = "STUB: not implemented"; return "" }

func (d SqliteDialect) DropIndexSuffix() string {
	_ = "STUB: not implemented"

	// With sqlite, there technically isn't a TRUNCATE statement,
	// but a DELETE FROM uses a truncate optimization:
	// http://www.sqlite.org/lang_delete.html
	return ""
}

func (d SqliteDialect) TruncateClause() string { _ = "STUB: not implemented"; return "" }

// Returns "?"
func (d SqliteDialect) BindVar(i int) string { _ = "STUB: not implemented"; return "" }

func (d SqliteDialect) InsertAutoIncr(exec SqlExecutor, insertSql string, params ...interface{}) (int64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d SqliteDialect) QuoteField(f string) string { _ = "STUB: not implemented"; return "" }

// sqlite does not have schemas like PostgreSQL does, so just escape it like normal
func (d SqliteDialect) QuotedTableForQuery(schema string, table string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d SqliteDialect) IfSchemaNotExists(command, schema string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d SqliteDialect) IfTableExists(command, schema, table string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d SqliteDialect) IfTableNotExists(command, schema, table string) string {
	_ = "STUB: not implemented"
	return ""
}
