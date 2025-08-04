package read_config

import (
	"fmt"
	"github.com/BurntSushi/toml"
	"go-vite-tailwind-admin/internal/infra/utils"
	"os"
	"path"
	"path/filepath"
	"runtime"
)

func getCurrentDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	return filepath.Dir(filename)
}

var (
	rootPath string
)

type ReadConfigParam struct {
	IsDebug       bool
	DebugConfName string
	ProdConfName  string
}

func Get[T any](param ReadConfigParam, config *T) (string, error) {
	var configPath string
	if param.IsDebug {
		rootPath = utils.BackwardDir(getCurrentDir(), 3)
		configPath = fmt.Sprintf("%s/%s.toml", utils.BackwardDir(getCurrentDir(), 3), param.DebugConfName)
	} else {
		exePath, err := os.Executable()
		if err != nil {
			return "", err
		}
		rootPath = exePath
		configPath = path.Join(filepath.Dir(rootPath), fmt.Sprintf("%s.toml", param.ProdConfName))
	}
	if _, err := toml.DecodeFile(configPath, config); err != nil {
		return "", err
	}
	return rootPath, nil
}
