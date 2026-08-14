package renamer

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
)

type pathType int

const (
	typeNotExist pathType = iota
	typeFile
	typeDir
)

func getNewFileName(fileName string) string {
	re, err := regexp.Compile(`_[\d]{3}`)
	if err != nil {
		fmt.Println(err)
		return fileName
	}
	return re.ReplaceAllStringFunc(fileName, func(s string) string {
		num, _ := strconv.Atoi(s[1:])
		return fmt.Sprintf(" (%d of 10)", num)
	})
}

func renameFunc(fileDir string) error {
	absFileDir, err := filepath.Abs(fileDir)
	if err != nil {
		return err
	}
	fileAbsPath := filepath.Dir(absFileDir)
	fileFullName := filepath.Base(absFileDir)
	newFileFullName := getNewFileName(fileFullName)
	err = os.Rename(
		filepath.Join(fileAbsPath, fileFullName),
		filepath.Join(fileAbsPath, newFileFullName),
	)
	if err != nil {
		return err
	}
	fmt.Println("Find File:", filepath.Join(fileAbsPath, newFileFullName))
	return nil
}

func checkPathType(path string) pathType {
	attr, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return typeNotExist
	}
	if !attr.IsDir() {
		return typeFile
	} else {
		return typeDir
	}
}

func FileRecusion(path string) (bool, error) {
	typeCheck := checkPathType(path)
	switch typeCheck {
	case typeDir:
		err := filepath.Walk(
			path,
			func(path string, info fs.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if !info.IsDir() {
					err := renameFunc(path)
					if err != nil {
						return err
					}
				}
				return nil
			},
		)
		if err != nil {
			return false, err
		}
	case typeFile:
		err := renameFunc(path)
		if err != nil {
			return false, err
		}
	case typeNotExist:
		return false, fs.ErrNotExist
	}
	return true, nil
}
