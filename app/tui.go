package app

import (
	"github.com/spf13/cobra"

	"github.com/bububa/elliot/internal/gateway/tui"
)

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "start TUI application",
	RunE: func(cmd *cobra.Command, args []string) error {
		return tui.Start(cmd.Context())
	},
}
