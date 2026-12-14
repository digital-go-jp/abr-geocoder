package repository

import (
	"database/sql"
	"fmt"
	"strconv"
)

func scanStr(ns sql.Null[string]) string {
	if ns.Valid {
		return ns.V
	}
	return ""
}

func scanOpt[T any](n sql.Null[T]) *T {
	if n.Valid {
		v := n.V
		return &v
	}
	return nil
}

// padID returns an id the cache holds as an integer in its zero-padded form.
func padID(n sql.Null[int64], width int) sql.Null[string] {
	if !n.Valid {
		return sql.Null[string]{}
	}
	return sql.Null[string]{V: fmt.Sprintf("%0*d", width, n.V), Valid: true}
}

// idArg returns an id as the integer the cache holds, or nil, which matches no row, when it is not a number.
func idArg(id string) any {
	n, err := strconv.Atoi(id)
	if err != nil {
		return nil
	}
	return n
}
