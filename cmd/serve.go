package cmd

import (
	"alirezaaminii.github.io/link-shortener/internal/bootstrap"
	"github.com/spf13/cobra"
)

var ServeCmd = &cobra.Command{
	Use:   "serve",
	Short: "Serve the HTTP server",
	Run: func(cmd *cobra.Command, args []string) {
		bootstrap.StartServer()
	},
}
