package main

import (
	"context"
	"fmt"
	"log"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"io/ioutil"
	"os/exec"
	"strings"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) SetTablesDirectory() string {
	selection, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Choose your vpx table directory",
		ShowHiddenFiles: false,
	})
	if err != nil {
		fmt.Print("oops")
	}
	return selection
}

func (a *App) ListVPXFiles(directory string) []string {
	items, _ := ioutil.ReadDir(directory)
	var result []string
	for _, item := range items {
		if item.IsDir() {
		} else {
			// handle file there
			if strings.Contains(item.Name(), "vpx") {
				result = append(result, item.Name())
			}
		}
	}
	return result
}

func (a *App) LaunchTable(directory string, table string) string {
	table_path := directory + "/" + table
	cmd := exec.Command("VPinballX_GL", "-play", table_path)
	err := cmd.Run()
	if err != nil {
		log.Fatalf("table path: %s\n", err)
	}
	return "ok"
}
