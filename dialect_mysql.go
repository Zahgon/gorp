// Copyright 2012 James Cooper. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package gorp

import (
	"reflect"
	"time"
)

// Implementation of Dialect for MySQL databases.
type MySQLDialect struct {

	// Engine is the storage engine to use "InnoDB" vs "MyISAM" for example
	Engine string

	// Encoding is the character encoding to use for created tables
	Encoding string
}

func (d MySQLDialect) QuerySuffix() string { _ = "STUB: not implemented"; return "" }

func (d MySQLDialect) ToSqlType(val reflect.Type, maxsize int, isAutoIncr bool) string {
	_ = "STUB: not implemented"
	return ""
}

/* == About varchar(N) ==
 * N is number of characters.
 * A varchar column can store up to 65535 bytes.
 * Remember that 1 character is 3 bytes in utf-8 charset.
 * Also remember that each row can store up to 65535 bytes,
 * and you have some overheads, so it's not possible for a
 * varchar column to have 65535/3 characters really.
 * So it would be better to use 'text' type in stead of
 * large varchar type.
 */

// Returns auto_increment
func (d MySQLDialect) AutoIncrStr() string { _ = "STUB: not implemented"; return "" }

func (d MySQLDialect) AutoIncrBindValue() string { _ = "STUB: not implemented"; return "" }

func (d MySQLDialect) AutoIncrInsertSuffix(col *ColumnMap) string {
	_ = "STUB: not implemented"

	// Returns engine=%s charset=%s  based on values stored on struct
	return ""
}

func (d MySQLDialect) CreateTableSuffix() string { _ = "STUB: not implemented"; return "" }

func (d MySQLDialect) CreateIndexSuffix() string { _ = "STUB: not implemented"; return "" }

func (d MySQLDialect) DropIndexSuffix() string { _ = "STUB: not implemented"; return "" }

func (d MySQLDialect) TruncateClause() string { _ = "STUB: not implemented"; return "" }

func (d MySQLDialect) SleepClause(s time.Duration) string { _ = "STUB: not implemented"; return "" }

// Returns "?"
func (d MySQLDialect) BindVar(i int) string { _ = "STUB: not implemented"; return "" }

func (d MySQLDialect) InsertAutoIncr(exec SqlExecutor, insertSql string, params ...interface{}) (int64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d MySQLDialect) QuoteField(f string) string { _ = "STUB: not implemented"; return "" }

func (d MySQLDialect) QuotedTableForQuery(schema string, table string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d MySQLDialect) IfSchemaNotExists(command, schema string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d MySQLDialect) IfTableExists(command, schema, table string) string {
	_ = "STUB: not implemented"
	return ""
}

func (d MySQLDialect) IfTableNotExists(command, schema, table string) string {
	_ = "STUB: not implemented"
	return ""
}
