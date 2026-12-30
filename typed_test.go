package di

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type namedFunc func() int

func TestGlobal_Get(t *testing.T) {
	t.Run("returns the cached singleton", func(t *testing.T) {
		Clear()
		defer Clear()
		require.NoError(t, BindAs[Database](newMockDatabase))

		db1, err := Get[Database]()
		require.NoError(t, err)
		var db2 Database
		require.NoError(t, Resolve(&db2))
		assert.Same(t, db1, db2)
	})

	t.Run("struct type falls back to the pointer binding", func(t *testing.T) {
		Clear()
		defer Clear()
		require.NoError(t, BindNamed("primary", func() *mockDatabase {
			return &mockDatabase{connected: true}
		}))

		db, err := GetNamed[mockDatabase]("primary")
		require.NoError(t, err)
		assert.True(t, db.connected)
	})

	t.Run("converts assignable types without calling the constructor again", func(t *testing.T) {
		Clear()
		defer Clear()
		calls := 0
		require.NoError(t, BindAs[namedFunc](func() func() int {
			calls++
			return func() int { return 7 }
		}, WithTransient()))

		f, err := Get[namedFunc]()
		require.NoError(t, err)
		assert.Equal(t, 7, f())
		assert.Equal(t, 1, calls)
	})

	t.Run("nil pointer of a concrete type is a valid result", func(t *testing.T) {
		Clear()
		defer Clear()
		require.NoError(t, Bind(func() *mockDatabase { return nil }))

		db, err := Get[*mockDatabase]()
		require.NoError(t, err)
		assert.Nil(t, db)
	})

	t.Run("returns the zero value with an error", func(t *testing.T) {
		Clear()
		defer Clear()
		_, err := Get[Database]()
		assert.EqualError(t, err, "no binding found for type di.Database with name ''")

		require.NoError(t, Bind(func() (Database, error) {
			return &mockDatabase{}, errors.New("connection refused")
		}))
		db, err := Get[Database]()
		assert.EqualError(t, err, "connection refused")
		assert.Nil(t, db)
	})
}

func TestGlobal_GetAll(t *testing.T) {
	Clear()
	defer Clear()

	all, err := GetAll[Database]()
	require.NoError(t, err)
	assert.Empty(t, all)

	require.NoError(t, BindAs[Database](newMockDatabase))
	require.NoError(t, BindAs[Database](newMockDatabase, WithName("replica")))
	all, err = GetAll[Database]()
	require.NoError(t, err)
	assert.Len(t, all, 2)
}

func TestGlobal_BindValue(t *testing.T) {
	t.Run("value is injected into dependents", func(t *testing.T) {
		Clear()
		defer Clear()
		db := &mockDatabase{}
		require.NoError(t, BindValue[Database](db))
		require.NoError(t, BindAs[UserService](newUserService))

		svc, err := Get[UserService]()
		require.NoError(t, err)
		assert.Same(t, db, svc.(*userServiceImpl).db)
	})

	t.Run("inferred type is the static type of the value", func(t *testing.T) {
		Clear()
		defer Clear()
		require.NoError(t, BindValue(&mockDatabase{}, WithName("primary")))

		_, err := GetNamed[*mockDatabase]("primary")
		assert.NoError(t, err)
		_, err = GetNamed[Database]("primary")
		assert.Error(t, err)
	})

	t.Run("nil interface fails the bind", func(t *testing.T) {
		Clear()
		defer Clear()
		assert.EqualError(t, BindValue[Database](nil), "container: can't bind nil value as di.Database")
	})
}

func TestGlobal_BindAsKeepsCallerOptions(t *testing.T) {
	Clear()
	defer Clear()

	options := make([]BindOption, 1, 2)
	options[0] = WithSingleton()
	require.NoError(t, BindAs[Database](newMockDatabase, options...))
	assert.Nil(t, options[:2][1])
}

func TestContainer_ResolveNilPointer(t *testing.T) {
	container := New()
	require.NoError(t, container.Bind(newMockDatabase))

	var db *mockDatabase // passed without &
	assert.EqualError(t, container.Resolve(db), "target must be a non-nil pointer")
}
