package config

import (
	env "go-vite-tailwind-admin/internal/infra/env"
	"go-vite-tailwind-admin/internal/vender/read_config"
	"log"
	"sync"
)

type Conf struct {
	ParamsOut   string `toml:"paramsOut"`
	RequestOut  string `toml:"requestOut"`
	HandlerOut  string `toml:"handlerOut"`
	ServiceOut  string `toml:"serviceOut"`
	PageOut     string `toml:"pageOut"`
	RoutePath   string `toml:"routePath"`
	PageTmpl    string `toml:"pageTmpl"`
	HandlerTmpl string `toml:"handlerTmpl"`
	ServiceTmpl string `toml:"serviceTmpl"`
}

var (
	globalConfig Conf
	once         sync.Once
	RootPath     string
	err          error
)

func Init() Conf {
	once.Do(func() {

		RootPath, err = read_config.Get[Conf](read_config.ReadConfigParam{
			IsDebug:       env.Debug,
			DebugConfName: "generate_config",
			ProdConfName:  "generate_config",
		}, &globalConfig)
		if err != nil {
			log.Fatal("获取配置文件失败:", err)
			return
		}
	})
	return globalConfig
}
