package metamodel_test

import (
	"errors"
	"testing"

	"go.laravel.com/schema"

	"github.com/laragopher/metamodel"
)

func TestParseMorph(t *testing.T) {
	cases := map[string]metamodel.Morph{
		"": metamodel.MorphID, "id": metamodel.MorphID, "numeric": metamodel.MorphID, "ID": metamodel.MorphID,
		"uuid": metamodel.MorphUUID, "UUID": metamodel.MorphUUID,
		"ulid": metamodel.MorphULID, "Ulid": metamodel.MorphULID,
		"string": metamodel.MorphString, "String": metamodel.MorphString,
	}
	for text, want := range cases {
		got, err := metamodel.ParseMorph(text)
		if err != nil || got != want {
			t.Errorf("ParseMorph(%q) = %q, %v; want %q", text, got, err, want)
		}
	}

	_, err := metamodel.ParseMorph("int")
	var morphErr *metamodel.MorphError
	if !errors.Is(err, metamodel.ErrMorph) || !errors.As(err, &morphErr) || morphErr.Given != "int" {
		t.Fatalf("ParseMorph(int) error = %v", err)
	}
	if want := `metamodel: unknown morph key type "int"`; err.Error() != want {
		t.Errorf("message = %q, want %q", err, want)
	}
}

func TestColumnsPerKind(t *testing.T) {
	// sqlite reports an integer for the id kind and a varchar for the uuid and
	// ulid kinds; it cannot tell apart the two string kinds or the unsigned flag.
	cases := map[metamodel.Morph]string{
		metamodel.MorphID: "INTEGER", metamodel.MorphUUID: "varchar", metamodel.MorphULID: "varchar",
		metamodel.MorphString: "varchar",
	}
	for kind, wantID := range cases {
		t.Run(string(kind), func(t *testing.T) {
			ctx := migrate(t, "owned", func(b *schema.Blueprint) {
				b.ID()
				kind.Columns(b, "owner", "owned_owner_index")
			})

			got := columnTypes(t, ctx, "owned")
			if got["owner_type"] != "varchar" || got["owner_id"] != wantID {
				t.Fatalf("owner_type=%q owner_id=%q, want varchar and %q", got["owner_type"], got["owner_id"], wantID)
			}
			assertIndex(t, ctx, "owned", "owned_owner_index", []string{"owner_type", "owner_id"})
		})
	}
}

func TestColumnsDefaultIndexName(t *testing.T) {
	ctx := migrate(t, "owned", func(b *schema.Blueprint) { metamodel.MorphUUID.Columns(b, "owner") })

	assertIndex(t, ctx, "owned", "owned_owner_type_owner_id_index", []string{"owner_type", "owner_id"})
}

func TestNullableColumns(t *testing.T) {
	ctx := migrate(t, "owned", func(b *schema.Blueprint) {
		metamodel.MorphULID.NullableColumns(b, "owner", "owned_owner_index")
		metamodel.MorphString.NullableColumns(b, "label")
		metamodel.MorphID.Columns(b, "strict")
	})

	columns, err := schema.Columns(ctx, "owned")
	if err != nil {
		t.Fatal(err)
	}
	nullable := map[string]bool{}
	for _, column := range columns {
		nullable[column.Name] = column.Nullable
	}
	if !nullable["owner_type"] || !nullable["owner_id"] || !nullable["label_type"] || !nullable["label_id"] || nullable["strict_type"] || nullable["strict_id"] {
		t.Errorf("nullable = %v", nullable)
	}
	assertIndex(t, ctx, "owned", "owned_owner_index", []string{"owner_type", "owner_id"})
}

func TestUnknownMorphPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("an unknown kind did not panic")
		}
	}()
	metamodel.Morph("int").Columns(&schema.Blueprint{}, "owner")
}
