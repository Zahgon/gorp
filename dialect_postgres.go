// Copyright 2012 James Cooper. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package gorp

import (
	"reflect"
	"time"
)

type PostgresDialect struct {
	suffix          string
	LowercaseFields bool
}

func (d PostgresDialect) QuerySuffix() string { _ = "STUB: not implemented"; return "" }

func (d PostgresDialect) ToSqlType(val reflect.Type, maxsize int, isAutoIncr bool) string {
	_ = "STUB: not implemented"
	return ""
}

// Returns empty string
func (d PostgresDialect) AutoIncrStr() string { _ = "STUB: not implemented"; return "" }

func (d PostgresDialect) AutoIncrBindValue() string { _ = "STUB: not implemented"; return "" }

func (d PostgresDialect) AutoIncrInsertSuffix(col *ColumnMap) string {
	_ = "STUB: not implemented"
	return ""
}

// Returns suffix
func (d PostgresDialect) CreateTableSuffix() string { _ = "STUB: not implemented"; return "" }

func (d PostgresDialect) CreateIndexSuffix() string { _ = "STUB: not implemented"; return "" }

func (d PostgresDialect) DropIndexSuffix() string { _ = "STUB: not implemented"; return "" }

func (d PostgresDialect) TruncateClause() string { _ = "STUB: not implemented"; return "" }

func (d PostgresDialect) SleepClause(s time.Duration) string { _ = "STUB: not implemented"; return "" }

// Returns "$(i+1)"
func (d PostgresDialect) BindVar(i int) string { _ = "STUB: not implemented"; return "" }

func (d PostgresDialect) InsertAutoIncrToTarget(exec SqlExecutor, insertSql string, target interface{}, params ...interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (d PostgresDialect) QuoteField(f string) string { _ = "STUB: not implemented"; return "" }

func (d PostgresDialect) QuotedTableForQuery(schema string, table string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d PostgresDialect) IfSchemaNotExists(command, schema string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d PostgresDialect) IfTableExists(command, schema, table string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d PostgresDialect) IfTableNotExists(command, schema, table string) string {
	_ = "STUB: not implemented"
	return ""
}
