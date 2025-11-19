package main

import (
	"context"
	"fmt"
	"log"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"os"
	"os/exec"
	"strings"
	"path/filepath"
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
	ConfigInitialize()
	a.ctx = ctx
}

func (a *App) SetTablesDirectory() string {
	configInitialized := ConfigInitialized()
	var selection string
	var err error
	if configInitialized {
		selection = ConfigReadString("tablesdirectory")
	} else {
		selection, err = runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
			Title: "Choose your vpx table directory",
			ShowHiddenFiles: false,
		})
		ConfigInitialize()
		ConfigWriteString("tablesdirectory", selection)
		if err != nil {
			fmt.Print("oops")
		}
	}
	fmt.Print(selection)
	return selection
}

func (a *App) ListVPXFiles(directory string) []string {
	var result []string
	err := filepath.Walk(directory,
		func(path string, file os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if strings.HasSuffix(strings.ToLower(path), ".vpx") {
				result = append(result, path)
			}
			return nil
		})
	if err != nil {
		log.Fatal(err)
	}
	return result
}

func (a *App) LaunchTable(path string) string {
	cmd := exec.Command("/home/deck/.local/bin/vpinball/VPinballX_GL", "-play", path)
	err := cmd.Run()
	if err != nil {
		log.Fatalf("table path: %s\n", path)
	}
	return "ok"
}
