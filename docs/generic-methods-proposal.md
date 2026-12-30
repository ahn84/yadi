# Proposal: typed container API with Go 1.27 generic methods

Status: accepted and implemented. This records the reasoning; for the current design, see [design.md](design.md).

## Summary

Add typed methods to `*Container`, next to the existing pointer-based ones:

```go
func (c *Container) Get[T any]() (T, error)
func (c *Container) GetNamed[T any](name string) (T, error)
func (c *Container) GetAll[T any]() ([]T, error)
func (c *Container) BindAs[T any](resolver any, options ...BindOption) error
func (c *Container) BindValue[T any](value T, options ...BindOption) error
```

Add matching package functions for the global container (`BindAs` already exists there).

- Nothing is removed, and `go.mod` can stay at `go 1.22`.
- `Bind` stays non-generic: Go still can't express a useful type constraint for it.

```go
// before
var db Database
if err := c.Resolve(&db); err != nil { ... }
c.Bind(NewPostgresDB, di.As[Database]())
c.Bind(func() Config { return cfg })

// after
db, err := c.Get[Database]()
c.BindAs[Database](NewPostgresDB)
c.BindValue(cfg)
```

## What changed in Go

Since [Go 1.27](https://go.dev/doc/go1.27), methods of concrete types can declare type parameters. `design.md` rejects `c.BindAs[T](...)` because "Go methods can't take type parameters", which is no longer true.

Two limits still apply:

- Interface methods can't have type parameters, and a generic method can't implement an interface method.
- Type arguments aren't inferred from the assignment target. `db, err = c.Get()` doesn't compile; it must be `c.Get[Database]()`.

## Problems in the current API

| Problem | Today | With this proposal |
| --- | --- | --- |
| Forgotten `&` on a nil `*Service` variable | `c.Resolve(s)` compiles, then panics inside `reflect` | Not possible with `Get`; `Resolve` returns an error |
| Forgotten `&` on other variables | Runtime error `target must be a pointer` | Not possible with `Get` |
| `ResolveAll` when nothing is bound | Leaves old contents in the slice | `GetAll` returns a new, empty result |
| `BindAs` | Global container only | Also on `*Container` |
| Binding an existing value | Needs a closure | `BindValue`, with the value checked against `T` at compile time |
| Allocation per `Resolve` | The target escapes to the heap | None for a cached singleton |

The return shape `(T, error)` also matches `Lazy[T].Resolve`, which already works this way.

## Design

### Why new names instead of a generic `Resolve[T]`

Go has no overloading, so a generic `Resolve[T]()` would replace `Resolve(target)` and break every caller. The pointer form is also still needed:

- User code may hide the container behind an interface such as `interface{ Resolve(any) error }`. A generic method can't implement that.
- The target type may only be known at run time.
- Users on toolchains older than 1.27 need it.

### File layout and Go version

The logic goes in ordinary generic functions, which work on Go 1.22. Only the thin methods need 1.27:

```go
// generic.go
//go:build go1.27

package di

func (c *Container) Get[T any]() (T, error) { return get[T](c, "") }
```

The build constraint raises the language version for that file only. Older toolchains skip the file.

| Toolchain | Global `di.Get[T]()` | `c.Get[T]()` |
| --- | --- | --- |
| 1.26 | works | undefined |
| 1.27, `go 1.22` in the caller's `go.mod` | works | works |
| 1.27, `go 1.27` in the caller's `go.mod` | works | works |

### Resolution

Move the lookup from `ResolveNamed` into one shared helper, so both forms keep the same locking, cycle check, struct fallback and errors:

```go
func (c *Container) instance(t reflect.Type, name string) (any, error)

func get[T any](c *Container, name string) (T, error) {
	v, err := c.instance(reflect.TypeFor[T](), name)
	if err != nil {
		var zero T
		return zero, err
	}
	if t, ok := v.(T); ok {
		return t, nil
	}
	// As[T] accepts assignable but non-identical types, so the assertion can fail.
	var t T
	reflect.ValueOf(&t).Elem().Set(reflect.ValueOf(v))
	return t, nil
}
```

The fallback is required. `As[Handler]()` accepts a constructor returning a plain `func()`, and asserting that value to `Handler` fails. The fallback must convert the value it already has: resolving again would run a transient constructor twice.

`Lazy[T].Resolve` can call `get` as well.

### `BindValue`

- It registers `func() T { return value }`, so lookup, injection and `ResolveAll` need no changes.
- It rejects a nil interface value at bind time. Otherwise the error would only appear on first resolve.
- `T` is inferred from the argument's static type. `c.BindValue(pg)` binds `*postgresDB`; to bind the interface, write `c.BindValue[Database](pg)`. The documentation should say this clearly.

### Two existing bugs to fix along the way

- `ResolveNamed` panics on a nil pointer. Return an error instead.
- Global `BindAs` uses `append(options, As[T]())`. If the caller passes a slice with spare capacity, this writes into the caller's array. Clip the capacity first: `options[:len(options):len(options)]`.

## Main risk: calling `Get` inside a constructor

`Get` makes it tempting to use the container as a service locator:

```go
c.Bind(func() ServiceA { b, _ := c.Get[ServiceB](); return newA(b) }) // don't
```

These dependencies aren't in the function signature, so `checkCycles` can't see them. If two singletons do this to each other, they **deadlock** instead of returning the cycle error. Even without a cycle, the nested read lock can deadlock with a waiting `Bind`.

`Resolve` already has this problem, but `Get` makes it easier to hit. The doc comments on `Get` should say to use it at the composition root (`main`, tests), and to use parameters or `Lazy[T]` in constructors.

## Rejected alternatives

| Alternative | Why not |
| --- | --- |
| `BindAs[T any, I T](func() I)`, to check at compile time that the constructor implements `T` | Doesn't compile: `cannot use a type parameter as constraint` |
| `Bind[T](func() T)` | `func() *postgresDB` isn't assignable to `func() Database`, and it doesn't allow parameters |
| `Bind1[T, A]`, `Bind2[T, A, B]`, ... | Go has no variadic type parameters. Adds many methods and still can't check that dependencies are bound |
| `Bind[T](func(*Container) (T, error))` | Hides dependencies from cycle detection, as described above |
| Typed option methods instead of `As[T]` | `As[T]()` already combines with every `Bind*` method. Keep it |

`BindAs` therefore still checks assignability at run time, during the bind.

## Evidence

Tested with a prototype outside the repository, on Go 1.27.3 and Go 1.26.0:

- The existing test suite passes on both, with `go.mod` at `go 1.22`. The 1.27 run used `-race`.
- Prototype tests cover the fallback conversion, a transient constructor running once, struct fallback, constructor errors, nil values and the `BindAs` fix.
- The deadlock described above was reproduced.

Resolving a cached singleton as an interface (Ryzen 7 PRO 5850U, median of 3 runs):

| Call | ns/op | allocs/op |
| --- | --- | --- |
| `Resolve(&db)`, current code | 94 | 1 |
| `Resolve(&db)`, after the refactor | 101 | 1 |
| `Get[Database]()` | 38 | 0 |

`Resolve` came out about 7 ns slower after the refactor. The speedup is a side benefit; the reason to do this is the clearer and safer API.

## Rollout

1. Extract `instance`, fix the two bugs, and add tests for both.
2. Add the helpers and global functions, then `generic.go`. Put tests that call the generic methods behind `//go:build go1.27`.
3. Run CI on one toolchain older than 1.27 and one at 1.27 or later, since each compiles a different set of files.
4. Update the README, examples and `design.md`, including its "Why an option, not a new method" section. Show `Get` first, and describe `Resolve` as the form for interfaces and run-time types.

## Decisions

- **Names:** `Get`/`GetNamed`/`GetAll`, which are short and distinct from `Resolve*`. The alternative was `ResolveAs[T]`.
- **Additive, not breaking.** The module is still at v0 (latest tag `v0.0.2`), so replacing `Resolve(target)` with `Resolve[T]()` was possible, though it would have broken existing users. It would have given a smaller API, but required Go 1.27 and lost the uses listed under "Why new names".
