package db

import (
	"context"
	"database/sql"
	"math"
	"testing"
)

// SQLite 1.64's Go 1.27 RowsColumnScanner fast path must retain the
// database/sql conversions used by persisted file and user metadata.
func TestSQLiteScanConversions(t *testing.T) {
	d, err := New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	var lo, hi int64
	var number float64
	var text string
	var yes, no bool
	var nullText sql.NullString
	var nullInt sql.NullInt64
	var ptr *int64
	err = d.Conn().QueryRow(`SELECT -9223372036854775808, 9223372036854775807, 1.25, 42, 1, 0, NULL, NULL, 7`).Scan(&lo, &hi, &number, &text, &yes, &no, &nullText, &nullInt, &ptr)
	if err != nil {
		t.Fatal(err)
	}
	if lo != math.MinInt64 || hi != math.MaxInt64 || number != 1.25 || text != "42" || !yes || no || nullText.Valid || nullInt.Valid || ptr == nil || *ptr != 7 {
		t.Fatalf("unexpected conversions: %d %d %v %q %v %v %+v %+v %v", lo, hi, number, text, yes, no, nullText, nullInt, ptr)
	}
	if err := d.Conn().QueryRow(`SELECT NULL`).Scan(&ptr); err != nil || ptr != nil {
		t.Fatalf("nullable pointer: %v %v", ptr, err)
	}
	var narrow int8
	if err := d.Conn().QueryRow(`SELECT 128`).Scan(&narrow); err == nil {
		t.Fatal("integer overflow accepted")
	}
	if err := d.Conn().QueryRow(`SELECT 2`).Scan(&yes); err == nil {
		t.Fatal("invalid bool accepted")
	}
	var nilDest *int64
	if err := d.Conn().QueryRow(`SELECT 1`).Scan(nilDest); err == nil {
		t.Fatal("nil destination accepted")
	}
}

func TestSQLitePreparedTransactionLifecycle(t *testing.T) {
	d, err := New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if _, err := d.Conn().Exec(`CREATE TABLE lifecycle (n INTEGER)`); err != nil {
		t.Fatal(err)
	}
	stmt, err := d.Conn().Prepare(`INSERT INTO lifecycle VALUES (?)`)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{1, 2} {
		if _, err := stmt.Exec(n); err != nil {
			t.Fatal(err)
		}
	}
	if err := stmt.Close(); err != nil {
		t.Fatal(err)
	}
	for _, commit := range []bool{false, true} {
		tx, err := d.Conn().Begin()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(`INSERT INTO lifecycle VALUES (3)`); err != nil {
			tx.Rollback()
			t.Fatal(err)
		}
		if commit {
			err = tx.Commit()
		} else {
			err = tx.Rollback()
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := d.Conn().QueryRow(`SELECT count(*) FROM lifecycle`).Scan(&count); err != nil || count != 3 {
		t.Fatalf("transaction count %d: %v", count, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := d.Conn().ExecContext(ctx, `INSERT INTO lifecycle VALUES (4)`); err == nil {
		t.Fatal("cancelled operation succeeded")
	}
	rows, err := d.Conn().Query(`SELECT n FROM lifecycle`)
	if err != nil {
		t.Fatal(err)
	}
	if !rows.Next() {
		rows.Close()
		t.Fatal("expected rows")
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	if err := d.Conn().QueryRow(`SELECT count(*) FROM lifecycle`).Scan(&count); err != nil || count != 3 {
		t.Fatalf("pool unusable after early row close: %d %v", count, err)
	}
}
