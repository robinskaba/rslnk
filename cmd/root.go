package cmd

import (
	"log"
	"os"

	"github.com/spf13/cobra"
)

// set by goreleaser on release builds
var Version string = "dev"

var rootCmd = &cobra.Command{
	Use:     "rslnk",
	Short:   "tool for creating persistent Roblox Studio shortcuts",
	Long:    "tool for creating persistent Roblox Studio shortcuts with specific launch arguments",
	Example: "rslnk add \"My Game\" --places 123 --universe 456",
	Version: Version,
}

func Run() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	cobra.MousetrapHelpText = "" // enables running 'rslnk run' by clicking the extension in explorer.exe
	rootCmd.InitDefaultHelpCmd()

	err := rootCmd.Execute()
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
}
