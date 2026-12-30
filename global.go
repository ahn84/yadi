package di

var global = New()

// Bind registers a factory function in the global container.
// The resolver function's parameters will be automatically resolved when the return type is requested.
func Bind(resolver interface{}, options ...BindOption) error {
	return global.Bind(resolver, options...)
}

// BindAs registers a factory function in the global container under type T instead of its return type.
// It is a shorthand for Bind(resolver, append(options, As[T]())...).
func BindAs[T any](resolver interface{}, options ...BindOption) error {
	return bindAs[T](global, resolver, options)
}

// BindValue registers an existing value under type T in the global container.
// T is inferred from the static type of value; to bind it as an interface, name the type:
// BindValue[Database](db).
func BindValue[T any](value T, options ...BindOption) error {
	return bindValue(global, value, options)
}

// Get returns an instance of T from the global container.
// Call it where the application is assembled, not inside constructors: dependencies
// resolved there are invisible to cycle detection and can deadlock.
func Get[T any]() (T, error) {
	return get[T](global, "")
}

// GetNamed returns a named instance of T from the global container.
// Like Get, it must not be called inside constructors.
func GetNamed[T any](name string) (T, error) {
	return get[T](global, name)
}

// GetAll returns all instances of T, named and unnamed, from the global container.
// The result is empty if there are none. Like Get, it must not be called inside constructors.
func GetAll[T any]() ([]T, error) {
	return getAll[T](global)
}

// Resolve returns an instance from the global container by setting the value of the provided pointer.
// The target must be a pointer to the type you want to resolve.
func Resolve(target interface{}) error {
	return global.Resolve(target)
}

// ResolveNamed returns a named instance from the global container by setting the value of the provided pointer.
// The target must be a pointer to the type you want to resolve.
func ResolveNamed(target interface{}, name string) error {
	return global.ResolveNamed(target, name)
}

// ResolveAll returns all instances of a given type from the global container.
// The target must be a pointer to a slice of the type you want to resolve.
func ResolveAll(target interface{}) error {
	return global.ResolveAll(target)
}

// BindTransient is a convenience method for binding a transient instance in the global container.
func BindTransient(resolver interface{}, options ...BindOption) error {
	return global.BindTransient(resolver, options...)
}

// BindNamed is a convenience method for binding with a name in the global container.
func BindNamed(name string, resolver interface{}, options ...BindOption) error {
	return global.BindNamed(name, resolver, options...)
}

// BindNamedTransient is a convenience method for binding a named transient instance in the global container.
func BindNamedTransient(name string, resolver interface{}, options ...BindOption) error {
	return global.BindNamedTransient(name, resolver, options...)
}

// Clear removes all bindings from the global container.
func Clear() {
	global.Clear()
}
