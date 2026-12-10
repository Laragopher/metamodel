package metamodel

import (
	"errors"
	"fmt"
)

var (
	// ErrMorph matches the error returned when a morph key type is unknown.
	// Use [errors.Is]; the error itself is a [*MorphError].
	ErrMorph = errors.New("metamodel: unknown morph key type")

	// ErrTableInUse matches the error returned when a [Table] name changes
	// after it was read. Use [errors.Is]; the error itself is a [*TableError].
	ErrTableInUse = errors.New("metamodel: the table name was already read and cannot change")
)

// MorphError reports the text that [ParseMorph] did not recognize.
type MorphError struct {
	// Given is the text that was passed.
	Given string
}

// Error returns the message with the given text.
func (e *MorphError) Error() string {
	return fmt.Sprintf("metamodel: unknown morph key type %q", e.Given)
}

// Is reports whether target is [ErrMorph].
func (e *MorphError) Is(target error) bool { return target == ErrMorph }

// TableError reports the two names that conflict in a [Table].
type TableError struct {
	// Current is the name that was already read.
	Current string
	// Wanted is the different name that [Table.Set] refused.
	Wanted string
}

// Error returns the message with both names.
func (e *TableError) Error() string {
	return fmt.Sprintf("metamodel: table is already in use as %q, cannot change it to %q", e.Current, e.Wanted)
}

// Is reports whether target is [ErrTableInUse].
func (e *TableError) Is(target error) bool { return target == ErrTableInUse }
