package generate

import (
	"os"
	"path/filepath"

	"github.com/semay-cli/sql-crud/stemplates"
)

func GenerateMainAndManager(data stemplates.Data) {
	tmplMain := stemplates.LoadTemplate("main")
	tmplManager := stemplates.LoadTemplate("manager")
	if err := os.MkdirAll("internal/app", os.ModePerm); err != nil {
		panic(err)
	}
	cmdDir := "cmd/" + filepath.Base(data.ProjectName)
	if err := os.MkdirAll(cmdDir, os.ModePerm); err != nil {
		panic(err)
	}
	stemplates.WriteTemplateToFile(cmdDir+"/main.go", tmplMain, data)
	stemplates.WriteTemplateToFile("internal/app/manager.go", tmplManager, data)
}
