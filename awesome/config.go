package awesome

import (
	"fmt"
	"os"
	"path/filepath"
)

func userDataPath(filename string, mkdir bool) (string, error) {
	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	configDir := filepath.Join(userConfigDir, "golang-tool-completion")
	if mkdir {
		st, err := os.Stat(configDir)
		if err != nil && os.IsNotExist(err) {
			//nolint:gosec //0o755
			err = os.Mkdir(configDir, 0o755)
		} else if err == nil && !st.IsDir() {
			err = fmt.Errorf("not a directory: %v", configDir)
		}
		if err != nil {
			return "", err
		}
	}
	return filepath.Join(configDir, filename), nil
}
