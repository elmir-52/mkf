package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func createFile(fullPath string, force bool) error {
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create directory %s: %w", dir, err)
	}

	var (
		file *os.File
		err error
	)

	if force {
		file, err = os.Create(fullPath)
	} else {
		file, err = os.OpenFile(fullPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0666)
	}

	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("file already exists: %w", err)
		}
		return fmt.Errorf("create file %s: %w", fullPath, err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close file %s: %w", fullPath, err)
	}

	return nil
}

func main() {
	force := flag.Bool("f", false, "overwrite file if it already exists")
	flag.Parse()

	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: mkf <file_path>...")
		os.Exit(1)
	}

	for _, fullPath := range flag.Args() {
		if err := createFile(fullPath, *force); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

