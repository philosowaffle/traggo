package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTagDefinitionBeforeCreate(t *testing.T) {
	profileID := 1
	require.NoError(t, (&TagDefinition{Key: "a", ProfileID: &profileID}).BeforeCreate())
	require.EqualError(t, (&TagDefinition{Key: "a"}).BeforeCreate(), "profile is required")
	require.NoError(t, (&TagDefinition{Key: "a", CreateGlobal: true}).BeforeCreate())
	zero := 0
	require.EqualError(t, (&TagDefinition{Key: "a", ProfileID: &zero}).BeforeCreate(), "profile is required")
}

func TestDashboardBeforeCreate(t *testing.T) {
	profileID := 1
	zero := 0
	require.NoError(t, (&Dashboard{ProfileID: &profileID}).BeforeCreate())
	require.EqualError(t, (&Dashboard{ProfileID: &zero}).BeforeCreate(), "profile is required")
	require.EqualError(t, (&Dashboard{ProfileID: &profileID, GlobalScope: DashboardScopeAll}).BeforeCreate(), "profile is required")
	require.EqualError(t, (&Dashboard{}).BeforeCreate(), "profile is required")
	require.NoError(t, (&Dashboard{GlobalScope: DashboardScopeAll}).BeforeCreate())
	require.NoError(t, (&Dashboard{GlobalScope: DashboardScopeChosen}).BeforeCreate())
}
