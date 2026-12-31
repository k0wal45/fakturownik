package db

import (
	"database/sql"
	"testing"
)

// Baza z wersji 0.2.0 (schemat 2) zachowuje dane po migracji.
func TestMigrateFrom2(t *testing.T) {
	conn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetMaxOpenConns(1)
	all := migrations
	migrations = all[:2]
	err = Migrate(t.Context(), conn)
	migrations = all
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(t.Context(), `INSERT INTO contractors(ident, name, data) VALUES ('UE:CZ1', 'Klient', '{}')`); err != nil {
		t.Fatal(err)
	}
	for range 2 { // druga próba nic nie zmienia
		if err := Migrate(t.Context(), conn); err != nil {
			t.Fatal(err)
		}
	}
	var name string
	var main, polish sql.NullBool
	if err := conn.QueryRowContext(t.Context(), `SELECT name, pln_main, pln_polish FROM contractors`).Scan(&name, &main, &polish); err != nil {
		t.Fatal(err)
	}
	if name != "Klient" || main.Valid || polish.Valid {
		t.Errorf("%s %v %v", name, main, polish)
	}
}
