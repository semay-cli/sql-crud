package generate

import (
	"os"

	"github.com/semay-cli/sql-crud/stemplates"
)

func GenerateTracerEchoSetup(data stemplates.Data) {
	tmpl := stemplates.LoadTemplate("echoObserve")
	promTmpl := stemplates.LoadTemplate("prometheus")
	tmplMetric := stemplates.LoadTemplate("promyml")
	err := os.MkdirAll("internal/platform/observe", os.ModePerm)
	if err != nil {
		panic(err)
	}
	stemplates.WriteTemplateToFile("internal/platform/observe/tracer.go", tmpl, data)
	stemplates.WriteTemplateToFile("internal/platform/observe/prometheus.go", promTmpl, data)
	stemplates.WriteTemplateToFile("prometheus.yml", tmplMetric, data)
}

func GenerateTracerFiberSetup(data stemplates.Data) {
	tmpl := stemplates.LoadTemplate("fiberObserve")
	promTmpl := stemplates.LoadTemplate("prometheusFiber")
	tmplMetric := stemplates.LoadTemplate("promyml")
	err := os.MkdirAll("internal/platform/observe", os.ModePerm)
	if err != nil {
		panic(err)
	}
	stemplates.WriteTemplateToFile("internal/platform/observe/tracer.go", tmpl, data)
	stemplates.WriteTemplateToFile("internal/platform/observe/prometheus.go", promTmpl, data)
	stemplates.WriteTemplateToFile("prometheus.yml", tmplMetric, data)
}
