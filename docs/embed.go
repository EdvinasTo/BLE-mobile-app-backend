package docs

import _ "embed"

// OpenAPI is the API contract served by the HTTP router.
//
//go:embed openapi.yaml
var OpenAPI []byte

// SwaggerUI is the static entry page for the hosted API docs.
//
//go:embed index.html
var SwaggerUI []byte
