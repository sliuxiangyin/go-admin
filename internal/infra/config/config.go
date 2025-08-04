package config

import (
	"github.com/gofiber/fiber/v3/log"
	env "go-vite-tailwind-admin/internal/infra/env"
	"go-vite-tailwind-admin/internal/vender/read_config"
	"sync"
)

type Config struct {
	Server   Server   `toml:"server"`
	Database Database `toml:"database"`
	Jwt      Jwt      `toml:"jwt"`
}
type Jwt struct {
	SecretKey    string   `toml:"secretKey"`
	Expire       int      `toml:"expire"`
	SkipJWTPaths []string `toml:"skip_jwt_paths"` // 新增：需要跳过JWT校验的
}

type Server struct {
	Port           int    `toml:"port"`
	Host           string `toml:"host"`
	BackendAddress string `toml:"backendAddress"`
}

type Database struct {
	Driver string `toml:"driver"`
	DSN    string `toml:"dsn"`
}

var (
	globalConfig Config
	once         sync.Once
	RootPath     string
	err          error
)

func Init() Config {

	once.Do(func() {

		RootPath, err = read_config.Get[Config](read_config.ReadConfigParam{
			IsDebug:       env.Debug,
			DebugConfName: "dev_config",
			ProdConfName:  "config",
		}, &globalConfig)
		if err != nil {
			log.Fatal("获取配置文件失败:", err)
			return
		}
	})
	return globalConfig
}
