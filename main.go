package main

import (
	"embed"
	"io/fs"
	"log"

	"github.com/egoist/mygo"
)

//go:embed web/*
var embeddedAssets embed.FS

func main() {
	webFS, err := fs.Sub(embeddedAssets, "web")
	if err != nil {
		log.Fatalf("load embedded web assets: %v", err)
	}

	mygo.Bind(CalculatorService{})
	mygo.SetFrontend(webFS)

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "LumenPlan 照度计算器",
			URL:   "/",
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
