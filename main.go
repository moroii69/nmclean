package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"nmclean/deleter"
	"nmclean/ui"
)

var (
	rootCmd = &cobra.Command{
		Use:   "nmclean",
		Short: "Clean up node_modules directories",
		Long:  "A tool to scan, size, and interactively delete node_modules directories",
		RunE:  run,
	}

	path   string
	dryRun bool
)

func init() {
	rootCmd.Flags().StringVarP(&path, "path", "p", ".", "Path to scan")
	rootCmd.Flags().BoolVarP(&dryRun, "dry-run", "d", false, "Dry run mode")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	modules, err := ui.Run(path, dryRun, ctx)
	if err != nil {
		return err
	}

	if len(modules) == 0 {
		fmt.Println("No node_modules directories found.")
		return nil
	}

	selected := false
	for _, mod := range modules {
		if mod.Selected {
			selected = true
			break
		}
	}

	if !selected {
		fmt.Println("No directories selected for deletion.")
		return nil
	}

	// deeleting the selected
	d := deleter.New()
	deleteCh := d.Delete(ctx, modules, dryRun)
	for result := range deleteCh {
		if result.Error != nil {
			fmt.Printf("Error deleting %s: %v\n", result.Path, result.Error)
		} else {
			fmt.Printf("Deleted %s\n", result.Path)
		}
	}

	return nil
}
