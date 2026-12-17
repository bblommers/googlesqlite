package googlesqlite_test

import (
	"context"
	"database/sql"
	"fmt"
	"runtime"
	"testing"
)

// TestTableFunctionSurvivesGarbageCollection calls a table function after
// the garbage collector has run and the analyzer's heap has been churned.
// The catalog holds the function's C++ object by raw pointer, so the Go
// handle that owns it must stay reachable for as long as the catalog does.
func TestTableFunctionSurvivesGarbageCollection(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("googlesqlite", ":memory:?_test=tvf_handle_lifetime")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	if _, err := db.ExecContext(ctx,
		`CREATE TABLE FUNCTION add_one(x INT64) AS (SELECT x + 1 AS y)`); err != nil {
		t.Fatalf("CREATE TABLE FUNCTION: %v", err)
	}
	for round := 0; round < 50; round++ {
		for i := 0; i < 3; i++ {
			runtime.GC()
		}
		// Reuse whatever the analyzer's allocator was handed back.
		for i := 0; i < 20; i++ {
			var n int64
			q := fmt.Sprintf(`SELECT LENGTH(CONCAT('%0*d', 'x'))`, 8+i*16, round)
			if err := db.QueryRowContext(ctx, q).Scan(&n); err != nil {
				t.Fatalf("round %d: churn: %v", round, err)
			}
		}
		var y int64
		if err := db.QueryRowContext(ctx, `SELECT y FROM add_one(41)`).Scan(&y); err != nil {
			t.Fatalf("round %d: calling the table function: %v", round, err)
		}
		if y != 42 {
			t.Fatalf("round %d: y = %d, want 42", round, y)
		}
	}
}
