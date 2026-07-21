package ds

import "slices"

// EntityType defines the type of the entity content.
type EntityType string

// Supported entity types.
const (
	EntityTypePage EntityType = "page"
)

// EntityTypes lists all supported entity types.
var EntityTypes = []EntityType{
	EntityTypePage,
}

// Valid reports whether the entity type is supported.
func (t EntityType) Valid() bool {
	return slices.Contains(EntityTypes, t)
}
