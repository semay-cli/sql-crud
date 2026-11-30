package manager

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/semay-cli/sql-crud/generate"
	"github.com/semay-cli/sql-crud/stemplates"
	"github.com/spf13/cobra"
)

var (
	echocli = &cobra.Command{
		Use:   "echo",
		Short: "generate the basic structure file to start app using echo",
		Long:  `generate the basic structure file to start app using echo`,
		Run: func(cmd *cobra.Command, args []string) {

			// Initialize the project settings
			stemplates.InitProjectJSON()
			stemplates.RenderData.ProjectName = stemplates.ProjectSettings.ProjectName
			stemplates.RenderData.AppNames = stemplates.ProjectSettings.AppNames
			stemplates.RenderData.AuthAppType = stemplates.ProjectSettings.AuthAppType

			appName, _ := cmd.Flags().GetString("app")
			globalName, _ := cmd.Flags().GetBool("global")

			if appName != "" {
				handleAppDirectory(appName)
				if err := stemplates.LoadData(config_file); err != nil {
					fmt.Printf("Error loading data: %v\n", err)
					return
				}

				// generate.GenerateFiberAppMiddleware(stemplates.RenderData)
				stemplates.ProjectSettings.CurrentAppName = appName
				stemplates.RenderData.CurrentAppName = appName
				stemplates.RenderData.AuthAppName = stemplates.ProjectSettings.AuthAppName
				generate.GenerateEchoAppMiddleware(stemplates.RenderData)
				generate.GenerateEchoSetup(stemplates.RenderData)
				if stemplates.ProjectSettings.AuthAppName == appName {
					generate.GenerateUtilsApp(stemplates.ProjectSettings)
					generate.GenerateSSOLogin(stemplates.ProjectSettings)
				}

			} else if globalName {
				generate.GenerateGlobalEchoAppMiddleware(stemplates.RenderData)
				generate.GenerateAppEchoGlobal(stemplates.RenderData)
				runSwagInitForApps()
			} else {
				fmt.Println("No app name specified")
			}
			stemplates.CommonCMD()
		},
	}
)

//	func runSwagInitForApps() {
//		stemplates.InitProjectJSON()
//		for _, appName := range stemplates.ProjectSettings.AppNames {
//			appSlug := strings.ReplaceAll(appName, "-", "_")
//			appDir := filepath.Join("internal", "modules", appSlug)
//			if _, err := os.Stat(appDir); os.IsNotExist(err) {
//				appDir = appName // legacy layout
//			}
//			dirArg := fmt.Sprintf("%s,internal/platform/common", appDir)
//			outputDir := filepath.Join(appDir, "docs")
//
//			cmd := exec.Command(
//				"swag", "init",
//				"--generalInfo", "setup.go",
//				"--output", outputDir,
//				"--dir", dirArg,
//			)
//			fmt.Printf("Running: swag init --generalInfo setup.go --output %s --dir %s\n", outputDir, dirArg)
//
//			if err := cmd.Run(); err != nil {
//				fmt.Printf("Error generating swagger for app '%s': %v\n", appName, err)
//			} else {
//				fmt.Printf("Swagger generated for app '%s'\n", appName)
//			}
//		}
//	}
func runSwagInitForApps() {
	stemplates.InitProjectJSON()
	//projBase := filepath.Base(stemplates.ProjectSettings.ProjectName)
	//cmdDir := filepath.Join("cmd", projBase)

	for _, appName := range stemplates.ProjectSettings.AppNames {
		appSlug := strings.ReplaceAll(appName, "-", "_")
		appDir := filepath.Join("internal", "modules", appSlug)
		if _, err := os.Stat(appDir); os.IsNotExist(err) {
			appDir = appName // legacy layout
		}
		//dirArg := fmt.Sprintf("%s,internal/platform/common,%s", cmdDir, appDir)
		dirArg := fmt.Sprintf("%s,internal/platform/common,%s", appDir, appDir)
		outputDir := filepath.Join(appDir, "docs")

		args := []string{
			"init",
			"-g", "setup.go",
			"--dir", dirArg,
			"--parseInternal",
			"-o", outputDir,
		}
		cmd := exec.Command("swag", args...)
		fmt.Printf("Running: swag %s\n", strings.Join(args, " "))

		if err := cmd.Run(); err != nil {
			fmt.Printf("Error generating swagger for app '%s': %v\n", appName, err)
		} else {
			fmt.Printf("Swagger generated for app '%s'\n", appName)
		}
	}
}

func init() {
	echocli.Flags().StringP("app", "a", "", "Specify the app name, so that echo app will be generated")
	echocli.Flags().BoolP("global", "g", false, "basic echo app with for global, creates app.go( in manager package) and middleware.go on the main module takes true or false")
	echocli.Flags().StringVarP(&config_file, "config", "c", "config.json", "Specify the data file to load")
	goFrame.AddCommand(echocli)
}
