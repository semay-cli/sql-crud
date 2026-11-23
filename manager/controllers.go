package manager

import (
	"fmt"
	"os"
	"strings"

	"github.com/semay-cli/sql-crud/generate"
	"github.com/semay-cli/sql-crud/stemplates"
	"github.com/spf13/cobra"
)

var (

	// Controllers Cli for generating data models
	controllercli = &cobra.Command{
		Use:   "controller",
		Short: "Generate data models Controllers for the model",
		Long:  `This command generates data models crud Controllers(generates get,getone,create,update,delete and relations if available).`,
		Run:   runControllerCommand,
	}
)

// runControllerCommand handles the execution of the 'controller' command
func runControllerCommand(cmd *cobra.Command, args []string) {

	appName, _ := cmd.Flags().GetString("app")
	frameName, _ := cmd.Flags().GetString("frame")

	if appName == "" {
		fmt.Println("Error: --app flag is required.")
		return
	}

	// Change to the app's directory and load the config data
	if err := handleAppDirectoryAndLoadConfig(appName); err != nil {
		fmt.Println(err)
		return
	}

	// Auto-detect framework from setup.go when --frame is not specified.
	if frameName == "" {
		if content, err := os.ReadFile("setup.go"); err == nil {
			if strings.Contains(string(content), "gofiber/fiber") {
				frameName = "fiber"
			} else if strings.Contains(string(content), "labstack/echo") {
				frameName = "echo"
			}
		}
		// Fall back to fiber (the primary install path).
		if frameName == "" {
			frameName = "fiber"
		}
	}

	if frameName == "fiber" {
		generate.GenerateControllersFiber(stemplates.RenderData)
	} else {
		generate.GenerateControllers(stemplates.RenderData)
	}
	generate.GenerateControllerInit(stemplates.RenderData)
	stemplates.CommonCMD()
}

func init() {
	// Register flags for CRUD and Models commands
	controllercli.Flags().StringVarP(&config_file, "config", "c", "config.json", "Specify the data file to load")
	controllercli.Flags().StringP("frame", "f", "", "frame work to use for building fiber")
	controllercli.Flags().StringP("app", "a", "", "Set app name, e.g., \"blue-auth\"")

	// Register commands to the root (goFrame)

	goFrame.AddCommand(controllercli)
}
