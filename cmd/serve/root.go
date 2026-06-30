package serve

import (
	"fmt"
	commonConstants "go-base-api/common/constants"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
)

var port string // Variable to store the `--port` flag value

func NewServeCmd() *cobra.Command {
	r := gin.New()
	serveCmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the API server",
		Run: func(cmd *cobra.Command, args []string) {
			// Run the server on the specified port
			fmt.Printf("Starting server on port %s...\n", port)
			if err := r.Run(":" + port); err != nil {
				fmt.Printf("%sFailed to start server: %v%s\n", commonConstants.Red, err, commonConstants.Reset)
				return
			}
		},
	}

	defaultPort := os.Getenv("PORT")
	serveCmd.Flags().StringVarP(&port, "port", "p", defaultPort, "Port to run the server on")

	return serveCmd
}
