package main

import (
	"github.com/robinskaba/rslnk/cmd"
	"github.com/robinskaba/rslnk/internal/app"
)

func main() {
	// remove executables replaced by an update, once they are no longer running
	app.RemoveOldExecutables()
	cmd.Run()
}
