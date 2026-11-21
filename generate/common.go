package generate

import (
	"os"

	"github.com/semay-cli/sql-crud/stemplates"
)

func GenerateCommon(data stemplates.Data) {
	tmpl := stemplates.LoadTemplate("common")
	tmplItem := stemplates.LoadTemplate("commonitem")
	tmplSlice := stemplates.LoadTemplate("commonslice")
	tmplErrorMessages := stemplates.LoadTemplate("errorMessages")
	tmplErrorCodes := stemplates.LoadTemplate("errorCodes")
	tmplErrors := stemplates.LoadTemplate("errors")
	tmplJSONPool := stemplates.LoadTemplate("jsonFiber")
	tmplJSONPoolEcho := stemplates.LoadTemplate("jsonEcho")
	tmplQueryBuilder := stemplates.LoadTemplate("querybuilder")
	tmplQueryBuilderTest := stemplates.LoadTemplate("querybuilder_test")
	err := os.MkdirAll("internal/platform/common", os.ModePerm)
	if err != nil {
		panic(err)
	}

	err = os.MkdirAll("internal/platform/querybuilder", os.ModePerm)
	if err != nil {
		panic(err)
	}
	data.SetBackTick()
	stemplates.WriteTemplateToFile("internal/platform/common/common.go", tmpl, data)
	stemplates.WriteTemplateToFile("internal/platform/common/common_item.go", tmplItem, data)
	stemplates.WriteTemplateToFile("internal/platform/common/common_slice.go", tmplSlice, data)
	stemplates.WriteTemplateToFile("internal/platform/common/json.go", tmplJSONPool, data)
	stemplates.WriteTemplateToFile("internal/platform/common/json_echo.go", tmplJSONPoolEcho, data)
	stemplates.WriteTemplateToFile("internal/platform/common/error_messages.go", tmplErrorMessages, data)
	stemplates.WriteTemplateToFile("internal/platform/common/error_codes.go", tmplErrorCodes, data)
	stemplates.WriteTemplateToFile("internal/platform/common/errors.go", tmplErrors, data)
	stemplates.WriteTemplateToFile("internal/platform/querybuilder/query_builder.go", tmplQueryBuilder, data)
	stemplates.WriteTemplateToFile("internal/platform/querybuilder/query_builder_test.go", tmplQueryBuilderTest, data)
	GenerateStream(data)
}
