// Copyright 2012 James Cooper. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package gorp

import (
	"database/sql"
)

// SelectInt executes the given query, which should be a SELECT statement for a single
// integer column, and returns the value of the first row returned.  If no rows are
// found, zero is returned.
func SelectInt(e SqlExecutor, query string, args ...interface{}) (int64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// SelectNullInt executes the given query, which should be a SELECT statement for a single
// integer column, and returns the value of the first row returned.  If no rows are
// found, the empty sql.NullInt64 value is returned.
func SelectNullInt(e SqlExecutor, query string, args ...interface{}) (sql.NullInt64, error) {
	_ = "STUB: not implemented"
	return *new(sql.NullInt64), nil
}

// SelectFloat executes the given query, which should be a SELECT statement for a single
// float column, and returns the value of the first row returned. If no rows are
// found, zero is returned.
func SelectFloat(e SqlExecutor, query string, args ...interface{}) (float64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// SelectNullFloat executes the given query, which should be a SELECT statement for a single
// float column, and returns the value of the first row returned. If no rows are
// found, the empty sql.NullInt64 value is returned.
func SelectNullFloat(e SqlExecutor, query string, args ...interface{}) (sql.NullFloat64, error) {
	_ = "STUB: not implemented"
	return *new(sql.NullFloat64), nil
}

// SelectStr executes the given query, which should be a SELECT statement for a single
// char/varchar column, and returns the value of the first row returned.  If no rows are
// found, an empty string is returned.
func SelectStr(e SqlExecutor, query string, args ...interface{}) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// SelectNullStr executes the given query, which should be a SELECT
// statement for a single char/varchar column, and returns the value
// of the first row returned.  If no rows are found, the empty
// sql.NullString is returned.
func SelectNullStr(e SqlExecutor, query string, args ...interface{}) (sql.NullString, error) {
	_ = "STUB: not implemented"
	return *new(sql.NullString), nil
}

// SelectOne executes the given query (which should be a SELECT statement)
// and binds the result to holder, which must be a pointer.
//
// # If no row is found, an error (sql.ErrNoRows specifically) will be returned
//
// If more than one row is found, an error will be returned.
func SelectOne(m *DbMap, e SqlExecutor, holder interface{}, query string, args ...interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// Handle pointer to pointer

// FIXME: double negative, rename NonFatalError to FatalError

// FIXME: invert if/else
// check for multiple rows

// Initialize if nil

// only one row found

// No rows found, return a proper error.

func selectVal(e SqlExecutor, holder interface{}, query string, args ...interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func hookedselect(m *DbMap, exec SqlExecutor, i interface{}, query string,
	args ...interface{}) ([]interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Determine where the results are: written to i, or returned in list

func rawselect(m *DbMap, exec SqlExecutor, i interface{}, query string,
	args ...interface{}) ([]interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil

	// Write results to i directly?
}

// Selecting into a struct?
// Are the slice elements pointers (vs values)?

// get type for i, verifying it's a supported destination

// If the caller supplied a single struct/map argument, assume a "named
// parameter" query.  Extract the named arguments from the struct/map, create
// the flat arg slice, and rewrite the query to use the dialect's placeholder.

// Run the query

// Fetch the column names as returned from db

// Add results to one of these two slices.

// if error occured return rawselect

// time to exit from outer "for" loop

// this field is not present in the struct, so create a dummy
// value for rows.Scan to scan into
