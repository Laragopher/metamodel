package metamodel

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Morph is the key type of a polymorphic relation: the kind of the {name}_id
// column. A package keeps one in its config, so the application picks it.
type Morph string

const (
	// MorphID is an unsigned big integer key. It is the default.
	MorphID Morph = "id"
	// MorphUUID is a UUID key.
	MorphUUID Morph = "uuid"
	// MorphULID is a ULID key.
	MorphULID Morph = "ulid"
	// MorphString is a plain string key.
	MorphString Morph = "string"
)

// ParseMorph returns the [Morph] named by kind, ignoring case. An empty text
// and "numeric", the PHP name, mean [MorphID]. It returns a [*MorphError]
// for any other text, so a package can abort startup on a typo.
func ParseMorph(kind string) (Morph, error) {
	switch strings.ToLower(kind) {
	case "", "id", "numeric":
		return MorphID, nil
	case "uuid":
		return MorphUUID, nil
	case "ulid":
		return MorphULID, nil
	case "string":
		return MorphString, nil
	}

	return "", &MorphError{Given: kind}
}

// Columns adds {name}_type and {name}_id, with the key kind of m, and one index
// on both. The first index argument names that index; the framework's own
// morph helpers cannot name it. It panics when m is not a known kind, like
// the schema builder does for a wrong definition.
func (m Morph) Columns(t *schema.Blueprint, name string, index ...string) {
	m.columns(t, name, false, index)
}

// NullableColumns adds the same columns as [Morph.Columns], both accepting NULL.
func (m Morph) NullableColumns(t *schema.Blueprint, name string, index ...string) {
	m.columns(t, name, true, index)
}

func (m Morph) columns(t *schema.Blueprint, name string, nullable bool, index []string) {
	kind := t.String(name + "_type")
	var key *db.Column
	switch m {
	case MorphID:
		key = t.ForeignID(name + "_id")
	case MorphUUID:
		key = t.UUID(name + "_id")
	case MorphULID:
		key = t.ULID(name + "_id")
	case MorphString:
		key = t.String(name + "_id")
	default:
		panic((&MorphError{Given: string(m)}).Error())
	}
	if nullable {
		kind.Nullable()
		key.Nullable()
	}

	idx := t.Index(name+"_type", name+"_id")
	if len(index) > 0 {
		idx.Name(index[0])
	}
}
