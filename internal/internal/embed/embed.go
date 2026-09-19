package embed

import "embed"

//go:embed dist
var FrontendFS embed.FS

// Dist returns the frontend files as an FS
func Dist() (embed.FS, error) {
	return FrontendFS, nil
}
