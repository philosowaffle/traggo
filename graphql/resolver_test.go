package graphql

import (
	"context"
	"testing"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/stretchr/testify/assert"
)

func TestNewResolver_doesNotThrow(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	resolver := NewResolver(db.DB, 4, model.Version{Name: "oops", BuildDate: "date", Commit: "aeu"}, nil)
	resolver.RootMutation()
	resolver.RootQuery()
	version, e := resolver.RootQuery().Version(context.Background())
	assert.NoError(t, e)
	assert.Equal(t, &gqlmodel.Version{Name: "oops", BuildDate: "date", Commit: "aeu"}, version)
}
