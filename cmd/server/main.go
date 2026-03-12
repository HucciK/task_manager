package main

import (
	"task_manager/internal/app"

	"github.com/rs/zerolog"
)

func main() {
	l := zerolog.Nop()
	a := app.NewApp(l)
	if err := a.Run(); err != nil {
		panic(err)
	}
}
