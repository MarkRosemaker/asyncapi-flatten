// Package flatten promotes what an AsyncAPI 3.x document defines inline —
// schemas, messages, channel parameters and correlation IDs — into its
// components, and replaces each with a $ref to it. Simple scalar schemas stay
// where they are.
package flatten

import (
	"github.com/MarkRosemaker/asyncapi"
	"github.com/MarkRosemaker/errpath"
)

// Document flattens an entire AsyncAPI document in place: every schema worth a
// name, message, channel parameter and correlation ID it defines inline moves
// into the components, and a $ref takes its place.
//
// A schema in a keyword such as not, if or patternProperties, or in a trait,
// stays where it is. A reference into something that moves, such as
// #/channels/c/messages/m/payload, is not rewritten.
func Document(d *asyncapi.Document) error {
	if err := channels(d, d.Channels); err != nil {
		return &errpath.ErrField{Field: "channels", Err: err}
	}

	if err := components(d, d.Components); err != nil {
		return &errpath.ErrField{Field: "components", Err: err}
	}

	return nil
}
