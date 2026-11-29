// Package api exports the OpenAPI spec.
package api

import _ "embed"

// Spec is the OpenAPI document.
//
//go:embed openapi.json
var Spec []byte
