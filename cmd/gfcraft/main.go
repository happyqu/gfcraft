package main

import (
	"context"
	"fmt"
	"os"

	"github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/internal/cmd"
)

func main() {
	options, args, err := config.Parse(os.Args[1:], os.Getenv)
	if err == nil {
		err = cmd.RunProjectInstaller(context.Background(), append([]string{os.Args[0]}, args...), options.Env)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
