package generate

import (
	"os"

	"github.com/semay-cli/sql-crud/stemplates"
)

func GenerateStream(data stemplates.Data) {
	// create folder if not exists
	if err := os.MkdirAll("streaming", os.ModePerm); err != nil {
		panic("could not create directory")
	}

	tmplByte := stemplates.LoadTemplate("streamOne")
	tmplPool := stemplates.LoadTemplate("streamTwo")
	tmplChunk := stemplates.LoadTemplate("streamChunker")
	tmplJson := stemplates.LoadTemplate("streamJson")
	stemplates.WriteTemplateToFile("streaming/stream_byte.go", tmplByte, data)
	stemplates.WriteTemplateToFile("streaming/stream_pool.go", tmplPool, data)
	stemplates.WriteTemplateToFile("streaming/stream_chunk.go", tmplChunk, data)
	stemplates.WriteTemplateToFile("streaming/stream_json.go", tmplJson, data)
}
