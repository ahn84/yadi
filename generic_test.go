//go:build go1.27

package di

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContainer_GenericMethods(t *testing.T) {
	Clear()
	defer Clear()
	container := New()

	primary, replica := &mockDatabase{}, &mockDatabase{}
	require.NoError(t, container.BindValue[Database](primary))
	require.NoError(t, container.BindValue[Database](replica, WithName("replica")))
	require.NoError(t, container.BindAs[UserService](newUserService))

	svc, err := container.Get[UserService]()
	require.NoError(t, err)
	assert.Same(t, primary, svc.(*userServiceImpl).db)

	db, err := container.GetNamed[Database]("replica")
	require.NoError(t, err)
	assert.Same(t, replica, db)

	all, err := container.GetAll[Database]()
	require.NoError(t, err)
	assert.Len(t, all, 2)

	// The methods use their own container, not the global one.
	_, err = Get[Database]()
	assert.Error(t, err)
}
