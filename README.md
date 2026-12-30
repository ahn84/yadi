# YADI - Yet Another Dependency Injection

A modern, type-safe dependency injection library for Go that leverages generics and reflection to provide clean and efficient dependency injection.

## Features

- ✅ **Singleton-First Design**: Singleton instances by default for better performance and resource management.
- ✅ **Clean API**: Simple, idiomatic Go interface without verbose generics.
- ✅ **Automatic Dependency Resolution**: No manual wiring required.
- ✅ **Thread-Safe**: Concurrent binding and resolution.
- ✅ **Type Inference**: Automatic type detection from function signatures.
- ✅ **Lazy Resolution**: Built-in `Lazy[T]` type to handle circular dependencies.
- ✅ **Resolve All**: Resolve all instances of an interface.
- ✅ **Comprehensive Error Handling**: Clear, descriptive error messages.
- ✅ **Minimal Overhead**: Efficient reflection-based resolution.

## Installation

```bash
go get github.com/ahn84/yadi
```

## Quick Start

```go
package main

import (
	"fmt"
	"github.com/ahn84/yadi"
)

// Define your interfaces
type Database interface {
	Query(sql string) string
}

type UserService interface {
	GetUser(id int) string
}

// Implement your types
type postgresDB struct{}

func (p *postgresDB) Query(sql string) string {
	return "user data"
}

type userService struct {
	db Database
}

func (u *userService) GetUser(id int) string {
	return u.db.Query("SELECT * FROM users")
}

func main() {
	// Bind dependencies using the global container
	di.Bind(func() Database {
		return &postgresDB{}
	})

	di.Bind(func(db Database) UserService {
		return &userService{db: db}
	})

	// Resolve by type
	userSvc, err := di.Get[UserService]()
	if err != nil {
		panic(err)
	}

	// Use your service
	user := userSvc.GetUser(1)
	fmt.Println(user)
}
```

For more detailed examples, see the [examples](./examples) directory.

## API Reference

### Core Methods

#### `Bind(resolver interface{}, options ...BindOption) error`

Registers a factory function. The return type is automatically detected from the function signature. Creates singleton instances by default.

**Available Options:**
- `WithSingleton()`: Creates a singleton (default).
- `WithTransient()`: Creates transient instances (new instance every time).
- `WithName(string)`: Names the binding for multiple implementations.
- `WithEager()`: Creates instance immediately during binding.
- `As[T]()`: Binds the resolver under type `T` (typically an interface) instead of its return type.

### Binding Constructors as Interfaces

Constructors in Go usually return concrete types. Use `As[T]()` (or the `BindAs[T]` shorthand) to register them under an interface they implement:

```go
func NewPostgresDB() *postgresDB { return &postgresDB{} }

di.Bind(NewPostgresDB, di.As[Database]())
// or
di.BindAs[Database](NewPostgresDB)

db, err := di.Get[Database]() // *postgresDB
```

Binding fails if the constructor's return type does not implement `T`. `As[T]()` can be combined with any other option, such as `WithName`, `WithTransient`, or `WithEager`.

#### `BindValue[T any](value T, options ...BindOption) error`

Registers an existing value. `T` is inferred from the value's static type, so name it to bind the value as an interface:

```go
di.BindValue(cfg)          // bound as Config
di.BindValue[Database](db) // bound as Database, not *postgresDB
```

#### `Get[T any]() (T, error)`

Returns an instance of `T`. `GetNamed[T](name)` returns a named instance, and `GetAll[T]()` returns every instance of `T` as a slice.

```go
db, err := di.Get[Database]()
replica, err := di.GetNamed[Database]("replica")
all, err := di.GetAll[Database]()
```

Call these where you assemble the application, such as `main` or a test, **not inside constructors**. Dependencies resolved inside a constructor are invisible to cycle detection and can deadlock. Take them as parameters instead, or as `Lazy[T]`.

> The package-level functions work on Go 1.22 and later. The same methods on `*Container`, such as `c.Get[Database]()`, need a Go 1.27 or later toolchain. On older toolchains, use `c.Resolve(&db)`.

#### `Resolve(target interface{}) error`

Resolves a dependency into the provided pointer. Use it when the type is only known at run time, or when the container is hidden behind an interface, which generic methods can't implement.

#### `ResolveNamed(target interface{}, name string) error`

Resolves a named dependency into the provided pointer.

#### `ResolveAll(target interface{}) error`

Resolves all instances of a given type into the provided slice pointer.

### `Lazy[T]` for Circular Dependencies

YADI provides a `Lazy[T]` type to handle circular dependencies gracefully.

```go
type ServiceA struct {
    ServiceB di.Lazy[ServiceB]
}

type ServiceB struct {
    ServiceA *ServiceA
}

// Bind services with circular dependency
di.Bind(func(serviceB di.Lazy[ServiceB]) *ServiceA {
    return &ServiceA{ServiceB: serviceB}
})
di.Bind(func(serviceA *ServiceA) *ServiceB {
    return &ServiceB{ServiceA: serviceA}
})

// Resolve the services
serviceA, err := di.Get[*ServiceA]()

// Resolve the lazy dependency
serviceB, err := serviceA.ServiceB.Resolve()
```

### Convenience Methods

- `BindAs[T any](resolver interface{}, options ...BindOption) error`
- `BindTransient(resolver interface{}, options ...BindOption) error`
- `BindNamed(name string, resolver interface{}, options ...BindOption) error`
- `BindNamedTransient(name string, resolver interface{}, options ...BindOption) error`

### Container Methods

- `New() *Container`: Creates a new dependency injection container. It has the same methods as the package-level functions; the generic ones need Go 1.27.
- `Clear()`: Removes all bindings from the container.

## Examples

- [Simple Usage](./examples/simple)
- [Named Bindings](./examples/named)
- [Transient vs Singleton](./examples/transient)
- [Eager Initialization](./examples/eager)
- [Resolve All](./examples/resolveall)
- [Lazy Resolution (Circular Dependencies)](./examples/lazy)
- [Binding Constructors as Interfaces](./examples/bindas)

## Design Principles

1.  **Singleton-First**: Singleton instances by default for better resource management and performance.
2.  **Clean API**: Simple, idiomatic Go without verbose generic syntax.
3.  **Type Inference**: Automatic type detection from function signatures.
4.  **Performance Conscious**: Minimal runtime overhead with optimized reflection.
5.  **Developer Experience**: Simple, intuitive API with clear error messages.
6.  **Flexibility**: Support for complex dependency graphs and error handling.

## Contributing

We welcome contributions! Please see our [Contributing Guide](CONTRIBUTING.md) for details.

## License

MIT License - see [LICENSE](LICENSE) file for details.