package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/vitorpy/hugo-atproto/internal/config"
	"github.com/vitorpy/hugo-atproto/internal/publisher"
)

var (
	cfgFile string
	dryRun  bool
)

var rootCmd = &cobra.Command{
	Use:   "hugo-atproto",
	Short: "Publish Hugo posts to ATProto via Leaflet schema",
	Long: `hugo-atproto is a CLI tool that publishes Hugo blog posts to ATProto
using the Leaflet schema (pub.leaflet.document) for long-form publishing.`,
}

var publishCmd = &cobra.Command{
	Use:   "publish",
	Short: "Publish all posts to ATProto",
	Long:  `Scan Hugo blog directory and publish all posts to ATProto as Leaflets`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(cfgFile)
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		pub, err := publisher.New(cfg)
		if err != nil {
			return fmt.Errorf("failed to create publisher: %w", err)
		}

		if dryRun {
			fmt.Println("DRY RUN MODE - No changes will be made")
			return pub.DryRun()
		}

		return pub.Publish()
	},
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show publication status",
	Long:  `Display the current publication status of all blog posts`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(cfgFile)
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		pub, err := publisher.New(cfg)
		if err != nil {
			return fmt.Errorf("failed to create publisher: %w", err)
		}

		return pub.Status()
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "hugo-atproto.yaml", "config file path")
	publishCmd.Flags().BoolVar(&dryRun, "dry-run", false, "preview changes without publishing")

	rootCmd.AddCommand(publishCmd)
	rootCmd.AddCommand(statusCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
