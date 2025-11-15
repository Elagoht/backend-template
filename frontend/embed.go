package frontend

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var distFS embed.FS

// GetDistFS returns the embedded dist filesystem.
// If no frontend files are embedded (only placeholder files), returns nil.
func GetDistFS() (fs.FS, error) {
	// Check if dist directory has any meaningful files
	entries, err := distFS.ReadDir("dist")
	if err != nil {
		// If dist doesn't exist or can't be read, return nil
		return nil, nil
	}

	// Filter out placeholder files and check if there are actual frontend assets
	hasRealFiles := false
	placeholderFiles := map[string]bool{
		".gitkeep":  true,
		"empty.txt": true,
	}

	for _, entry := range entries {
		if !placeholderFiles[entry.Name()] {
			hasRealFiles = true
			break
		}
	}

	if !hasRealFiles {
		// No real frontend files embedded, return nil
		return nil, nil
	}

	return fs.Sub(distFS, "dist")
}
