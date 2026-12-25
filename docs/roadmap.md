# Roadmap

Work not yet done. An entry is deleted once it is.

## References into what moves

A reference that goes through something flattening moves, such as
`#/channels/c/messages/m/payload`, still has its old path afterwards, where
there is only a `$ref` now, so the document no longer loads. The command
refuses to write such a file. `Document` could point the reference to the
component instead: the reference still holds the value that moved.

## Schemas in the other keywords

Only `properties`, `items`, `additionalProperties`, `contentSchema`, `allOf`,
`oneOf` and `anyOf` are followed. A schema in `not`, `if`, `then`, `else`,
`patternProperties`, `additionalItems`, `contains`, `propertyNames` or
`definitions` stays inline, and so does whatever it holds.

## Traits

The headers and the correlation ID of a message trait stay inline, in a
message as among the components.

## Arrays of arrays

An array of arrays stays inline where an array of objects gets a name of its
own, although the array in it, and its items, do get one.

## asyncapi-compress

Flattening gives the same shape a name for each place it is found in. The
OpenAPI family has `openapi-compress` to collapse such near-duplicates; this
one has nothing that does.
