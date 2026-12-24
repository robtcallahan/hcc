package things

import (
	"fmt"
	"os"
	"path/filepath"
)

const dbPattern = "Library/Group Containers/JLMPQHK86H.com.culturedcode.ThingsMac/ThingsData-*/Things Database.thingsdatabase/main.sqlite"

func FindDatabase() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("error getting home directory: %w", err)
	}

	fullDBPattern := filepath.Join(homeDir, dbPattern)
	matches, err := filepath.Glob(fullDBPattern)
	if err != nil {
		return "", fmt.Errorf("error globbing database: %w", err)
	}

	switch len(matches) {
	case 0:
		return "", fmt.Errorf("no database found")
	case 1:
		return matches[0], nil
	default:
		return "", fmt.Errorf("multiple databases found")
	}
}
