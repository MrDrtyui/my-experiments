package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// Pong holds the schema definition for the Pong entity.
type Pong struct {
	ent.Schema
}

// Fields of the Pong.
func (Pong) Fields() []ent.Field {
	return []ent.Field{
		field.String("message"),
	}
}

// Edges of the Pong.
func (Pong) Edges() []ent.Edge {
	return nil
}
