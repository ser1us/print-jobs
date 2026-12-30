package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/commands"
	"app/tests"
)

func TestOnlyADatabaseThatNeedsAnUpdateIsBackedUp(t *testing.T) {
	client := tests.New(t)
	expect := func(want string) {
		t.Helper()
		if got, err := commands.NextMigration(client.Context()); err != nil || got != want {
			t.Errorf("next migration = %q, %v, want %q", got, err, want)
		}
	}

	expect("")
	const pending = "2026_12_30_120200_add_payment_reminded_at_to_prints_table"
	if _, err := db.Table("migrations").WhereEq("migration", pending).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	expect(pending)
	if _, err := db.Table("migrations").Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	expect("")
}
