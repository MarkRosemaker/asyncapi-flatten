package flatten

import (
	"github.com/MarkRosemaker/asyncapi"
	"github.com/MarkRosemaker/errpath"
)

func schemaRefs(d *asyncapi.Document, ss asyncapi.Schemas, prefix string) error {
	for name, s := range ss.ByIndex() {
		if err := schemaRef(d, s, goName(prefix+" "+name), moveIfNecessary); err != nil {
			return &errpath.ErrKey{Key: name, Err: err}
		}
	}

	return nil
}
