package generate

import (
	"os"

	"github.com/semay-cli/sql-crud/stemplates"
)

func GenerateEchoSetup(data stemplates.Data) {
	tmpl := stemplates.LoadTemplate("echoSetup")
	stemplates.WriteTemplateToFile("setup.go", tmpl, data)
}

func GenerateFiberSetup(data stemplates.Data) {
	tmpl := stemplates.LoadTemplate("fiberSetup")
	stemplates.WriteTemplateToFile("setup.go", tmpl, data)
}

func GenerateEchoAppMiddleware(data stemplates.Data) {
	tmpl := stemplates.LoadTemplate("echoAppMiddleware")

	stemplates.WriteTemplateToFile("middleware.go", tmpl, data)
}

func GenerateFiberAppMiddleware(data stemplates.Data) {
	// tmpl := stemplates.LoadTemplate("echoAppMiddleware")

	// stemplates.WriteTemplateToFile("middleware.go", tmpl, data)
}

func GenerateGlobalEchoAppMiddleware(data stemplates.Data) {
	tmpl := stemplates.LoadTemplate("globalEchoMiddleware")
	tmplZap := stemplates.LoadTemplate("globalZapMiddleware")
	tmplJSONPool := stemplates.LoadTemplate("jsonPool")

	if err := os.MkdirAll("internal/app", os.ModePerm); err != nil {
		panic(err)
	}
	stemplates.WriteTemplateToFile("internal/app/middleware.go", tmpl, data)
	stemplates.WriteTemplateToFile("internal/app/zapmiddleware.go", tmplZap, data)
	stemplates.WriteTemplateToFile("internal/app/json.go", tmplJSONPool, data)
}

func GenerateAppEchoGlobal(data stemplates.Data) {
	tmpl := stemplates.LoadTemplate("globalEchoDig")
	// tmpl := stemplates.LoadTemplate("globalEchoApp")

	data.SetBackTick()
	stemplates.WriteTemplateToFile("internal/app/app.go", tmpl, data)
}

func GenerateGlobalFiberAppMiddleware(data stemplates.Data) {
	tmpl := stemplates.LoadTemplate("globalFiberMiddleware")
	tmplZap := stemplates.LoadTemplate("globalFiberZapMiddleware")
	tmplAdaptiveLimiter := stemplates.LoadTemplate("adaptiveLimiterFiber")

	if err := os.MkdirAll("internal/app", os.ModePerm); err != nil {
		panic(err)
	}
	stemplates.WriteTemplateToFile("internal/app/adaptive.go", tmplAdaptiveLimiter, data)
	stemplates.WriteTemplateToFile("internal/app/middleware.go", tmpl, data)
	stemplates.WriteTemplateToFile("internal/app/zapmiddleware.go", tmplZap, data)

}

func GenerateAppFiberGlobal(data stemplates.Data) {
	tmpl := stemplates.LoadTemplate("globalFiberDig")
	swaggerUiTmpl := stemplates.LoadTemplate("swagger_ui")
	// tmpl := stemplates.LoadTemplate("globalEchoApp")

	data.SetBackTick()
	stemplates.WriteTemplateToFile("internal/app/app.go", tmpl, data)
	stemplates.WriteTemplateToFile("internal/app/swagger_ui.go", swaggerUiTmpl, data)
}
