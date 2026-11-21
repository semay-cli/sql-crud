package generate

import (
	"os"

	"github.com/semay-cli/sql-crud/stemplates"
)

func GenerateDBConn(data stemplates.ProjectSetting) {
	tmpl := stemplates.LoadTemplate("database")
	tmplTest := stemplates.LoadTemplate("database_test")
	err := os.MkdirAll("internal/platform/database", os.ModePerm)
	if err != nil {
		panic(err)
	}
	stemplates.WriteTemplateToFileSetting("internal/platform/database/database.go", tmpl, data)
	stemplates.WriteTemplateToFileSetting("internal/platform/database/database_test.go", tmplTest, data)
}

func GenerateCacheService(data stemplates.ProjectSetting) {
	tmpl := stemplates.LoadTemplate("cache")
	redisTmpl := stemplates.LoadTemplate("cacheRedis")
	//rabbitTmpl := stemplates.LoadTemplate("rabbit")
	err := os.MkdirAll("internal/platform/cache", os.ModePerm)
	if err != nil {
		panic(err)
	}
	stemplates.WriteTemplateToFileSetting("internal/platform/cache/cache.go", tmpl, data)
	stemplates.WriteTemplateToFileSetting("internal/platform/cache/redis_cache.go", redisTmpl, data)
	//stemplates.WriteTemplateToFileSetting("messages/rabbit.go", rabbitTmpl, data)
}
