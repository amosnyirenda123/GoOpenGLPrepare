package prepare

import (
	"fmt"
	"os"
)


func ReadShaderFromFile(path string) (string, error) {
    // p := filepath.Join(os.TempDir(), path)

    data, err := os.ReadFile(path)
    if err != nil {
        return "", fmt.Errorf("failed to read shader file %q: %w", path, err)
    }

    return string(data) + "\x00", nil
}