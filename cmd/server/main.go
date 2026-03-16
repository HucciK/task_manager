package main

import (
	"flag"
	"task_manager/internal/app"

	"github.com/rs/zerolog"
)

func main() {
	l := zerolog.Nop()
	a := app.NewApp(l)
	if err := a.Run(configPath()); err != nil {

		panic(err)
	}
}

func configPath() string {
	p := flag.String("config-path", "../../config.local.yaml", "path to config")
	flag.Parse()
	return *p
}
