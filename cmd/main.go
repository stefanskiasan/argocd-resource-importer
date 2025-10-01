package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/stefanskiasan/argocd-resource-importer/pkg/discovery"
	"github.com/stefanskiasan/argocd-resource-importer/pkg/server"
)

var rootCmd = &cobra.Command{
	Use:   "resource-importer",
	Short: "ArgoCD Resource Importer - Discover and import unmanaged K8s resources",
	Long: `ArgoCD Config Management Plugin that discovers unmanaged Kubernetes resources
and automatically imports them as Helm charts with ArgoCD Applications.`,
}

var discoverCmd = &cobra.Command{
	Use:   "discover",
	Short: "Discover unmanaged resources in the cluster",
	Run: func(cmd *cobra.Command, args []string) {
		namespace, _ := cmd.Flags().GetString("namespace")
		outputDir, _ := cmd.Flags().GetString("output-dir")

		if err := discovery.DiscoverResources(namespace, outputDir); err != nil {
			fmt.Fprintf(os.Stderr, "Error discovering resources: %v\n", err)
			os.Exit(1)
		}
	},
}

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start the Web UI server",
	Run: func(cmd *cobra.Command, args []string) {
		port, _ := cmd.Flags().GetInt("port")

		if err := server.Start(port); err != nil {
			fmt.Fprintf(os.Stderr, "Error starting server: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	discoverCmd.Flags().StringP("namespace", "n", "", "Namespace to scan (empty for all namespaces)")
	discoverCmd.Flags().StringP("output-dir", "o", "./output", "Output directory for generated charts")

	serverCmd.Flags().IntP("port", "p", 8080, "Port for the web UI")

	rootCmd.AddCommand(discoverCmd)
	rootCmd.AddCommand(serverCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
