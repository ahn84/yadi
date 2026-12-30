//go:build go1.27

package di

// Generic methods need Go 1.27. The build constraint keeps the module usable on older
// toolchains, which skip this file.

// Get returns an instance of T.
// Call it where the application is assembled, not inside constructors: dependencies
// resolved there are invisible to cycle detection and can deadlock.
func (c *Container) Get[T any]() (T, error) {
	return get[T](c, "")
}

// GetNamed returns a named instance of T. Like Get, it must not be called inside constructors.
func (c *Container) GetNamed[T any](name string) (T, error) {
	return get[T](c, name)
}

// GetAll returns all instances of T, named and unnamed. The result is empty if there are none.
// Like Get, it must not be called inside constructors.
func (c *Container) GetAll[T any]() ([]T, error) {
	return getAll[T](c)
}

// BindAs registers a factory function under type T instead of its return type.
// It is a shorthand for Bind(resolver, append(options, As[T]())...).
func (c *Container) BindAs[T any](resolver any, options ...BindOption) error {
	return bindAs[T](c, resolver, options)
}

// BindValue registers an existing value under type T.
// T is inferred from the static type of value; to bind it as an interface, name the type:
// c.BindValue[Database](db).
func (c *Container) BindValue[T any](value T, options ...BindOption) error {
	return bindValue(c, value, options)
}
