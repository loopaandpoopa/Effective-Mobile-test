package docs

import "embed"

//go:embed openapi.yaml
var spec embed.FS

func OpenAPIYAML() ([]byte, error) {
	return spec.ReadFile("openapi.yaml")
}
