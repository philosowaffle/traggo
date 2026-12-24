package graphql

import (
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlschema"
)

// NewDirective creates a new directive.
func NewDirective() gqlschema.DirectiveRoot {
	return gqlschema.DirectiveRoot{
		HasRole: auth.HasRole(),
	}
}
