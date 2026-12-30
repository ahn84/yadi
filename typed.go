package di

import (
	"fmt"
	"reflect"
)

// The functions below implement the typed API. They are ordinary generic functions so that
// the package-level API works on toolchains without generic methods (see generic.go).

func get[T any](c *Container, name string) (T, error) {
	value, err := c.instance(reflect.TypeFor[T](), name)
	if err != nil {
		var zero T
		return zero, err
	}
	if instance, ok := value.(T); ok {
		return instance, nil
	}

	// As[T] accepts types that are assignable but not identical to T, such as an unnamed
	// func type bound as a named one. The assertion fails for those, so convert the value.
	var instance T
	reflect.ValueOf(&instance).Elem().Set(reflect.ValueOf(value))
	return instance, nil
}

func getAll[T any](c *Container) ([]T, error) {
	var instances []T
	err := c.ResolveAll(&instances)
	return instances, err
}

func bindAs[T any](c *Container, resolver any, options []BindOption) error {
	// Clip the capacity so that append can't write into the caller's slice.
	return c.Bind(resolver, append(options[:len(options):len(options)], As[T]())...)
}

func bindValue[T any](c *Container, value T, options []BindOption) error {
	if any(value) == nil {
		return fmt.Errorf("container: can't bind nil value as %s", reflect.TypeFor[T]().String())
	}
	return c.Bind(func() T { return value }, options...)
}
