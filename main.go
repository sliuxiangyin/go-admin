package main

import (
	"embed"
	"go-vite-tailwind-admin/internal"
)

//go:embed public/**
var staticFiles embed.FS

func main() {
	internal.Boot(staticFiles)
}
