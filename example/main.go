package main

import (
	"github.com/happyqu/gfcraft"
	"github.com/happyqu/gfcraft/example/internal/article"
)

func main() {
	article.Register()
	gfcraft.Run()
}
