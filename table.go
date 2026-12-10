package metamodel

import "sync"

// Table holds the name of a package table, shared by its model and its
// migration. The model schema is read once per process, but a migration reads
// the name on each application, so a name that changed after the model read it
// would split them. Table turns that into an error.
type Table struct {
	mu   sync.Mutex
	name string
	read bool
}

// NewTable returns a Table that answers defaultName until [Table.Set] changes it.
func NewTable(defaultName string) *Table { return &Table{name: defaultName} }

// Name returns the table name and locks it. Call it from the model's
// TableName method and from the migration.
func (t *Table) Name() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.read = true

	return t.name
}

// Set changes the table name. It returns a [*TableError] when a different name
// was already read. Setting the current name is a no-op, so a package's
// Register can run many times.
func (t *Table) Set(name string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.read && name != t.name {
		return &TableError{Current: t.name, Wanted: name}
	}
	t.name = name

	return nil
}
