package libcore

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/sagernet/sing/common"
	E "github.com/sagernet/sing/common/exceptions"
	"github.com/ulikunitz/xz"
)

func Unxz(archive string, path string) error {
	i, err := os.Open(archive)
	if err != nil {
		return err
	}
	r, err := xz.NewReader(i)
	if err != nil {
		i.Close()
		return err
	}
	o, err := os.Create(path)
	if err != nil {
		i.Close()
		return err
	}
	_, err = io.Copy(o, r)
	i.Close()
	return err
}

func Unzip(archive string, path string) error {
	r, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer r.Close()

	destDir, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	err = os.MkdirAll(destDir, os.ModePerm)
	if err != nil {
		return err
	}

	destPrefix := destDir + string(os.PathSeparator)

	for _, file := range r.File {
		if strings.Contains(file.Name, "..") {
			return fmt.Errorf("illegal file path in zip: %s", file.Name)
		}

		filePath, err := filepath.Abs(filepath.Join(destDir, file.Name))
		if err != nil {
			return err
		}
		if filePath != destDir && !strings.HasPrefix(filePath, destPrefix) {
			return fmt.Errorf("illegal file path outside destination: %s", file.Name)
		}

		if file.FileInfo().IsDir() {
			err = os.MkdirAll(filePath, os.ModePerm)
			if err != nil {
				return err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(filePath), os.ModePerm); err != nil {
			return err
		}

		newFile, err := os.Create(filePath)
		if err != nil {
			return err
		}

		zipFile, err := file.Open()
		if err != nil {
			newFile.Close()
			return err
		}

		var errs error
		_, err = io.Copy(newFile, zipFile)
		errs = E.Errors(errs, err)
		errs = E.Errors(errs, common.Close(zipFile, newFile))
		if errs != nil {
			return errs
		}
	}

	return nil
}
