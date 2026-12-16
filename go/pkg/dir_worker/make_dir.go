package dir_worker

import (
	"errors"
	"os"
)

func Make(dirPath string) (string, error) {
	exist, err := DirExists(dirPath)
	if err != nil {
		return "", err
	}
	if exist {
		return dirPath, nil
	}

	err = os.Mkdir(dirPath, 0o755)
	if err != nil {
		return "", err
	}

	return dirPath, nil
}

func DirExists(path string) (bool, error) {
	info, err := os.Stat(path)

	if err == nil {
		return info.IsDir(), nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}
