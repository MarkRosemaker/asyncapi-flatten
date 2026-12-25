package flatten

import (
	"github.com/MarkRosemaker/asyncapi"
	"github.com/MarkRosemaker/errpath"
)

// messageRef promotes m to components/messages and flattens it. One that is a
// reference already is flattened where it is defined, so what it holds is
// named after the message rather than after the channel's key for it.
func messageRef(d *asyncapi.Document, m *asyncapi.MessageRef, name string) error {
	if m.Ref != nil {
		return nil
	}

	name = uniqueName(d.Components.Messages, name)
	d.Components.Messages.Set(name, &asyncapi.MessageRef{Value: m.Value})
	m.Ref = newRef("messages", name)

	return message(d, m.Value, name)
}

// message flattens a message's payload, headers and correlation ID. name is
// the message's own component name (or, for one not yet promoted, what it
// will become) — schemas and the correlation ID promoted from within it are
// named from it, as throughout this family: a message named "verifyProgress" gives its payload
// schema the name "VerifyProgress", not something derived from the payload's
// own (often absent) title.
func message(d *asyncapi.Document, m *asyncapi.Message, name string) error {
	typeName := goName(name)

	if m.Payload != nil {
		if err := schemaRef(d, m.Payload, typeName, moveIfNecessary); err != nil {
			return &errpath.ErrField{Field: "payload", Err: err}
		}
	}

	if m.Headers != nil {
		if err := schemaRef(d, m.Headers, typeName+"Headers", moveIfNecessary); err != nil {
			return &errpath.ErrField{Field: "headers", Err: err}
		}
	}

	if m.CorrelationID != nil {
		correlationIDRef(d, m.CorrelationID, typeName+"CorrelationId")
	}

	return nil
}
