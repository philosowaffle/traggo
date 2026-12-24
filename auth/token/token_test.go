package token

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHash(t *testing.T) {
	hashed := Hash("abc")
	require.Equal(t, "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad", hashed)
	require.Len(t, hashed, 64)
	require.Equal(t, hashed, Hash("abc"))
	require.NotEqual(t, Hash("abc"), Hash("abcd"))
}
