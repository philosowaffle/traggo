package model

// SchemaMarker records a one-shot data migration that has already run.
type SchemaMarker struct {
	Name string `gorm:"primary_key"`
}
