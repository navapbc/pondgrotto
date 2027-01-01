/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/navapbc/pondgrotto/pkg/grotto"
	"github.com/navapbc/pondgrotto/pkg/quack"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var LogLevel slog.LevelVar

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "pondgrotto",
	Short: "A small lake house",
	Long: `
When run standalone, pondgrotto will serve an in-memory DuckDB instance 
via Quack, intended for use as a stand-alone service.
	`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return config(cmd)
	},
	Run: func(cmd *cobra.Command, args []string) {
		configureLogger()

		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
		defer stop()

		host := viper.GetString("host")
		port, err := strconv.Atoi(viper.GetString("port"))
		if err != nil {
			slog.Error("port is not an int")
			os.Exit(-1)
		}
		token := viper.GetString("token")

		quacker := quack.Config{
			Host:           host,
			Port:           port,
			Token:          token,
			DisableSSL:     viper.GetBool("ssl.disable"),
			Serve:          viper.GetBool("serve"),
			LogLevel:       viper.GetString("log.level"),
			ExtensionsPath: viper.GetString("path.extensions"),
		}
		pond := grotto.GrottoConfig{
			Quack: quacker,
			// CatalogDirectory: viper.GetString("dir.data"),
			// DataDirectory:    viper.GetString("dir.catalog"),
		}

		g, err := grotto.Open(pond)
		if err != nil {
			slog.Error("could not establish grotto", "error", err.Error())
			return
		}

		slog.Info("quacking", "host", pond.Quack.Host, "port", pond.Quack.Port)

		mux := http.NewServeMux()
		mux.HandleFunc("/health", func(rw http.ResponseWriter, r *http.Request) { io.WriteString(rw, "quack") })
		go http.ListenAndServe(fmt.Sprintf("%s:%d", host, pond.Quack.Port+1), mux)
		slog.Info("healthcheck", "host", pond.Quack.Host, "port", pond.Quack.Port+1)

		<-ctx.Done()
		stop()
		if g != nil {
			g.Close()
		}

	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Global/persistent flags
	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.pondgrotto.yaml)")
	// Only parsed when running `pondgrotto` directly
	rootCmd.Flags().String("host", "127.0.0.1", "Host to listen on for quack clients")
	rootCmd.Flags().String("port", "9494", "Port to listen on for quack clients")
	rootCmd.Flags().String("token", "default-too-short", "Token must be at least 48 characters and high entropy")
}

func config(cmd *cobra.Command) error {
	// Defaults set here are overridden by env vars
	viper.SetDefault("log.level", "error")
	viper.SetEnvPrefix("PONDGROTTO")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()
	// Override config with comamnd line flags
	return viper.BindPFlags(cmd.Flags())
}

func configureLogger() {
	LogLevel.Set(slog.LevelInfo)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: &LogLevel,
	}))

	if slices.Contains([]string{"debug", "DEBUG"}, viper.GetString("log.level")) {
		slog.Info("setting log level to DEBUG")
		LogLevel.Set(slog.LevelDebug)
	}
	slog.SetDefault(logger)
}
