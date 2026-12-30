package model

// All returns all schema instances.
// Order matters: a model must come after every table it REFERENCES.
func All() []interface{} {
	return []interface{}{
		new(User),
		new(Profile),
		new(TagDefinition),
		new(TagProfileOverride),
		new(SchemaMarker),
		new(Device),
		new(TimeSpan),
		new(TimeSpanTag),
		new(UserSetting),
		new(Dashboard),
		new(DashboardProfile),
		new(DashboardEntry),
		new(DashboardTagFilter),
		new(DashboardRange),
		new(QuickAddTagSet),
		new(QuickAddTagSetTag),
		new(QuickStartPin),
		new(QuickStartPinTag),
	}
}
