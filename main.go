package main

import (
	"flag"
	"fmt"
	"go-base-api/cmd"
	"go-base-api/global"
	"go-base-api/initial"
	"net/http"
	"os"
	"time"
)

func main() {
	// Parse command-line flags
	flag.Parse()

	// Check if there are non-flag arguments (commands)
	args := flag.Args()
	if len(args) > 0 {
		runCmd(args)
		return
	}
	runServer()

}
func runCmd(args []string) {
	// Process command-line commands
	rootCmd := cmd.NewRootCmd()
	rootCmd.SetArgs(args) // Pass only non-flag arguments to Cobra
	if err := rootCmd.Execute(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}

func runServer() {
	r := initial.Run()

	srv := &http.Server{
		Addr:         ":" + global.Config.Server.Port,
		Handler:      r,
		ReadTimeout:  10 * time.Second, // Thời gian đọc request tối đa
		WriteTimeout: 60 * time.Second, // Thời gian ghi response tối đa
		IdleTimeout:  60 * time.Second, // Thời gian giữ kết nối khi idle
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Printf("Failed to start server: %v\n", err)
		os.Exit(1)
	}
}
