package cmd

import (
	"log"

	"github.com/spf13/cobra"
)

func Execute() {
	var rootCmd = &cobra.Command{
		Use:   "link-shortener",
		Short: "link-shortener is a CLI tool to shorten your links",
	}

	rootCmd.AddCommand(ServeCmd)
	err := rootCmd.Execute()

	if err != nil {
		log.Fatal(err)
	}
}
