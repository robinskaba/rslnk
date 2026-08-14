package cmd

import (
	"log"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "rslnk",
	Short:   "TODO",
	Long:    "TODO",
	Example: "TODO",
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
