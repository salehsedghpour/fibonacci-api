// Package domain holds route paths and errors.
package domain

// Route paths. The HTTP method is set in compose.go.
const (
	BaseAPIV1 = "/api/v1"

	RouteHealthz   = "/healthz"
	RouteFibonacci = BaseAPIV1 + "/fibonacci"
	RouteOpenAPI   = "/openapi.json"
	RouteDocs      = "/docs"
)
