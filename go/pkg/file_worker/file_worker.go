package file_worker

import (
	"fmt"
	"io"
	"os"
)

func CreateTextFile(savePath string, data []byte) error {
	createdFile, err := os.Create(savePath)
	if err != nil {
		return err
	}
	if _, err := createdFile.Write(data); err != nil {
		createdFile.Close() // закрываем, даже если запись упала
		return err
	}

	return createdFile.Close()
}

func CreateFile(savePath string, data io.Reader) error {
	out, err := os.Create(savePath)
	if err != nil {
		return fmt.Errorf("create file %s: %w", savePath, err)
	}
	defer out.Close()

	if _, err := io.Copy(out, data); err != nil {
		return fmt.Errorf("copy %s: %w", savePath, err)
	}
	return err
}
