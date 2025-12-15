package main

import (
	"flag"
	"fmt"
	"log"
	"main/base/appconfig"
	"main/controller"
	"main/middlewares"
	"main/router"
	"main/service"
	"strings"

	"github.com/gin-gonic/gin"
)

type CliFlags struct {
	ConfigPath string
	LogLevel   string
}

func ParseFlags() *CliFlags {
	var cliFlags CliFlags
	flag.StringVar(&cliFlags.ConfigPath,
		"config", "conf/app_cfg.yml", "path to config file")
	flag.StringVar(&cliFlags.LogLevel, "log-level", "INFO", "default log level")
	flag.Parse()
	return &cliFlags
}

var (
	server = gin.New()
)

func main(){
	cliFlags := ParseFlags()

	config, err := appconfig.NewConfig(cliFlags.ConfigPath)
	if err != nil {
		log.Panicf("Cannot load config %s, error %s", cliFlags.ConfigPath, err)
	}
	log.Printf("Server initializing with config: %+v\n", *config)

	if strings.ToLower(config.Server.Mode) == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	userservice := service.NewUser(config)
	server.Use(middlewares.Logger(), gin.Recovery(), middlewares.Cors(), middlewares.Validate(config, userservice))
	router.RegisterUser(server, 
		controller.NewUser(
			userservice,
		),
	)
	router.RegisterProduct(server, 
		controller.NewProduct(
			service.NewProduct(config),
		),
	)
	router.RegisterOrder(server,
		controller.NewOrder(
			service.NewOrder(config),
		),
	)
	server.Run(fmt.Sprintf("%s:%d", config.Server.Host, config.Server.Port))
}
