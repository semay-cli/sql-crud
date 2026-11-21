package generate

import (
	"os"

	"github.com/semay-cli/sql-crud/stemplates"
)

func GenerateConfig(data stemplates.Data) {
	tmpl := stemplates.LoadTemplate("config")
	tmplTest := stemplates.LoadTemplate("config_test")
	err := os.MkdirAll("configs", os.ModePerm)
	if err != nil {
		panic(err)
	}
	stemplates.WriteTemplateToFile("configs/configs.go", tmpl, data)
	stemplates.WriteTemplateToFile("configs/configs_test.go", tmplTest, data)

	tmplKeycloak := stemplates.LoadTemplate("utilsKeycloak")
	tmplbase64 := stemplates.LoadTemplate("utilsBase64")
	tmplEmail := stemplates.LoadTemplate("utilsEmail")
	tmplClient := stemplates.LoadTemplate("utilsClient")
	tmplSnowFlake := stemplates.LoadTemplate("utilsSnowFlake")
	tmplCsv := stemplates.LoadTemplate("utilsCsv")

	err = os.MkdirAll("internal/platform/utils", os.ModePerm)
	if err != nil {
		panic(err)
	}
	stemplates.WriteTemplateToFile("internal/platform/utils/keycloak.go", tmplKeycloak, data)
	stemplates.WriteTemplateToFile("internal/platform/utils/base64.go", tmplbase64, data)
	stemplates.WriteTemplateToFile("internal/platform/utils/email.go", tmplEmail, data)
	stemplates.WriteTemplateToFile("internal/platform/utils/apiClient.go", tmplClient, data)
	stemplates.WriteTemplateToFile("internal/platform/utils/snowflake.go", tmplSnowFlake, data)
	stemplates.WriteTemplateToFile("internal/platform/utils/csv.go", tmplCsv, data)
}

func GenerateCrons(data stemplates.Data) {
	tmpl := stemplates.LoadTemplate("chron")
	err := os.MkdirAll("internal/platform/crons", os.ModePerm)
	if err != nil {
		panic(err)
	}

	stemplates.WriteTemplateToFile("internal/platform/crons/cron.go", tmpl, data)
}

func GenerateConfigEnv(data stemplates.Data) {
	tmpl := stemplates.LoadTemplate("env")

	stemplates.WriteTemplateToFile("configs/.env", tmpl, data)
}

func GenerateConfigAppEnv(data stemplates.Data) {
	tmpl := stemplates.LoadTemplate("projectEnv")

	stemplates.WriteTemplateToFile("configs/.dev.env", tmpl, data)
	stemplates.WriteTemplateToFile("configs/.prod.env", tmpl, data)
}

func GenerateConfigTestEnv(data stemplates.Data) {
	tmpl := stemplates.LoadTemplate("testEnv")
	err := os.MkdirAll("tests", os.ModePerm)
	if err != nil {
		panic(err)
	}
	stemplates.WriteTemplateToFile("tests/.test.env", tmpl, data)
}
