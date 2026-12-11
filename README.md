# MetaModel

[![Tests](https://github.com/Laragopher/metamodel/actions/workflows/tests.yml/badge.svg?branch=0.x)](https://github.com/Laragopher/metamodel/actions/workflows/tests.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/laragopher/metamodel.svg)](https://pkg.go.dev/github.com/laragopher/metamodel)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Laragopher/metamodel)](go.mod)
[![License](https://img.shields.io/github/license/Laragopher/metamodel)](LICENSE.md)

Model helpers for Laravel Go packages: configurable morph columns and table names.

```go
import "github.com/laragopher/metamodel"

kind, err := metamodel.ParseMorph("uuid")
if err != nil {
	return err
}

schema.Create(ctx, table.Name(), func(t *schema.Blueprint) {
	t.ID()
	kind.Columns(t, "authenticatable", "authenticatable_index")
})
```

This is a library for **package authors**. It is not a `laravel.Package`: it has no `Register`, no settings and no environment variables.

## Keep this package free

[![](https://raw.githubusercontent.com/Laragear/MetaModel/HEAD/.github/assets/support.png)](https://github.com/sponsors/DarkGhostHunter)

Your support allows me to keep this package free, up-to-date and maintainable. Alternatively, you can **spread the word on social media**.

## Requirements

* Go 1.27 or later
* Laravel Go (`go.laravel.com`) v0.3.0

## Installation

```shell
go get github.com/laragopher/metamodel
```

## Morph columns

`Morph` is the key type of one polymorphic relation. Your package keeps one in its own config, so the application chooses it.

| Constant | Text for `ParseMorph` | `{name}_id` column |
|---|---|---|
| `MorphID` (default) | `""`, `id`, `numeric` | unsigned big integer |
| `MorphUUID` | `uuid` | UUID |
| `MorphULID` | `ulid` | ULID |
| `MorphString` | `string` | string |

`ParseMorph` ignores case and returns an error (`errors.Is(err, metamodel.ErrMorph)`) for any other text, so a package can abort startup on a typo.

`Columns` adds `{name}_type` (string) and `{name}_id`, plus one index over both. `NullableColumns` adds the same columns accepting NULL. The optional last argument names the index. The framework's `Blueprint.Morphs` cannot name it.

```go
metamodel.MorphUUID.Columns(t, "owner", "owner_index")         // owner_type, owner_id, index owner_index
metamodel.MorphID.NullableColumns(t, "target")                 // index {table}_target_type_target_id_index
```

Call it as often as you need: one `Morph` per relation, so a package may mix kinds.

## Table names

A model reads its table name once per process (`TableName()` is cached by the framework and shared by every application), while a migration reads it in each application. A `Table` is the one place both read from, and it refuses a change after the name was read.

```go
var table = metamodel.NewTable("two_factor_authentications")

func (Authentication) TableName() string { return table.Name() }

// In a configure function of your package:
if err := table.Set(cfg.Table); err != nil {
	return err // errors.Is(err, metamodel.ErrTableInUse)
}
```

Setting the name already in use is a no-op, so `Register` can run many times. A different name after a read returns an error instead of leaving the model and the migration on two tables. Applications in one process (tests) must share the name.

## Customizing your package's table

Package migrations are not published. Let the application add columns with a forward migration (`schema.Alter`), or expose a `Columns func(*schema.Blueprint)` in your package config and call it inside `schema.Create`.

## Differences from the PHP package

Dropped: `HasCustomization` and `customize()` (models are plain structs with no per-instance hook; the connection is chosen on the context), the fluent `CustomMigration` (`with`, `afterUp`, `beforeDown`, `down`: package migrations are not published and Laravel Go migrations are forward-only; use your package config or a forward migration), migration lookup by key (list several `db.Migration` values), model guessing from the backtrace, the connection argument, the deprecated `create()` and the "multiple morph calls" guard.

Fixed bugs (upstream PRs: [#10](https://github.com/Laragear/MetaModel/pull/10) for the first, [#12](https://github.com/Laragear/MetaModel/pull/12) for the second; PHP docs drift in [#11](https://github.com/Laragear/MetaModel/pull/11)):

- Running the same migration twice no longer throws: the helper keeps no state.
- An unknown morph type no longer falls back silently to the integer key: `ParseMorph` returns an error and `Columns` panics on an unknown `Morph`.

Other changes:

- `Table` is new: it guards the process-wide model schema cache.
- `numeric` is accepted as an alias of `id`.
- The unsigned flag of `MorphID` applies to MySQL and MariaDB only; the tests run on sqlite and cannot prove it.

## Security

If you discover any security-related issues, please contact the maintainer privately instead of using the issue tracker.

# License

This specific package version is licensed under the terms of the [MIT License](LICENSE.md), at the time of publishing.

[Laravel](https://laravel.com) is a Trademark of [Taylor Otwell](https://github.com/TaylorOtwell/). Copyright © 2011–2026 Laravel LLC.
