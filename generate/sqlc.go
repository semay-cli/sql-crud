package generate

import (
	"fmt"
	"os"
	"strings"

	"github.com/semay-cli/sql-crud/stemplates"
)

func GenerateSQLCModels(data stemplates.Data) {
	// tmpl := stemplates.LoadTemplate("sqlcyaml")
	queryTmpl := stemplates.LoadTemplate("sqlcdb")
	schemaTmpl := stemplates.LoadTemplate("sqlcschema")
	// create folder if not exists
	if err := os.MkdirAll("sqlc", os.ModePerm); err != nil {
		panic("could not create directory")
	}

	app_folder_name := strings.ToLower(strings.ReplaceAll(data.AppName, "-", "_"))
	if err := os.MkdirAll(fmt.Sprintf("../db/migration/%s", app_folder_name), os.ModePerm); err != nil {
		panic("could not create migration directory")
	}

	// stemplates.WriteTemplateToFile("sqlc.yaml", tmpl, data)
	stemplates.WriteTemplateToFile("sqlc/db.go", queryTmpl, data)
	stemplates.WriteTemplateToFile(fmt.Sprintf("../db/migration/%s/V1.00__%s_createschema_first.sql", app_folder_name, app_folder_name), schemaTmpl, data)
}
