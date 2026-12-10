package metamodel_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/laragopher/metamodel"
)

func TestTableDefaultAndSetBeforeRead(t *testing.T) {
	table := metamodel.NewTable("two_factor_authentications")
	if err := table.Set("auths"); err != nil {
		t.Fatalf("Set before Name: %v", err)
	}
	if got := table.Name(); got != "auths" {
		t.Errorf("Name() = %q, want auths", got)
	}
}

func TestTableDefaultName(t *testing.T) {
	if got := metamodel.NewTable("things").Name(); got != "things" {
		t.Errorf("Name() = %q, want things", got)
	}
}

func TestTableSetAfterReadFails(t *testing.T) {
	table := metamodel.NewTable("things")
	table.Name()

	err := table.Set("other")
	var tableErr *metamodel.TableError
	if !errors.Is(err, metamodel.ErrTableInUse) || !errors.As(err, &tableErr) || tableErr.Current != "things" || tableErr.Wanted != "other" {
		t.Fatalf("Set error = %v", err)
	}
	if want := `metamodel: table is already in use as "things", cannot change it to "other"`; err.Error() != want {
		t.Errorf("message = %q, want %q", err, want)
	}
	if got := table.Name(); got != "things" {
		t.Errorf("Name() = %q after a refused Set", got)
	}
}

func TestTableSetSameNameAfterReadIsNoop(t *testing.T) {
	table := metamodel.NewTable("things")
	table.Name()

	if err := table.Set("things"); err != nil {
		t.Errorf("Set same name: %v", err)
	}
}

// TestTableRace runs Name and Set from parallel goroutines; the race detector
// fails the test on unsynchronized access, and the name never changes once read.
func TestTableRace(t *testing.T) {
	table := metamodel.NewTable("things")

	var wg sync.WaitGroup
	for range 50 {
		wg.Add(2)
		go func() { defer wg.Done(); table.Name() }()
		go func() { defer wg.Done(); _ = table.Set("things") }()
	}
	wg.Wait()

	if got := table.Name(); got != "things" {
		t.Errorf("Name() = %q, want things", got)
	}
}
