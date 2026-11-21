package stemplates

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"text/template"
	"time"
)

// The templates are organized into domain subdirectories under temps/
// (core, config, database, models, services, controllers, framework/echo,
// framework/fiber, observability, logging, common, streaming, auth,
// apiclient, pages, test, deploy, utils). Embedding the whole tree lets the
// layout scale without a per-directory embed directive; LoadTemplate resolves
// a base name to its file anywhere in the tree via templatePaths.
//
//go:embed temps
var TemplateFS embed.FS

// templatePaths maps a template's base name (the file stem before ".tmpl")
// to its full path within the embedded "temps" tree. It is built once at
// package init by walking the embedded filesystem, so generators keep
// calling LoadTemplate("echoSetup") regardless of which subdirectory the
// file lives in. A duplicate stem panics at init — a guardrail against two
// templates silently shadowing each other.
var templatePaths = buildTemplatePaths()

func buildTemplatePaths() map[string]string {
	const root = "temps"
	idx := make(map[string]string)
	walkErr := fs.WalkDir(TemplateFS, root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		// Key by the file's base name without ".tmpl" — e.g. "echoSetup"
		// for temps/framework/echo/echoSetup.tmpl — so generators keep
		// calling LoadTemplate("echoSetup") regardless of subdirectory.
		base := d.Name()
		if !strings.HasSuffix(base, ".tmpl") {
			return nil
		}
		stem := strings.TrimSuffix(base, ".tmpl")
		if existing, dup := idx[stem]; dup {
			return fmt.Errorf("duplicate template stem %q: %s and %s", stem, existing, path)
		}
		idx[stem] = path
		return nil
	})
	if walkErr != nil {
		panic(fmt.Errorf("stemplates: failed to index embedded templates: %w", walkErr))
	}
	if len(idx) == 0 {
		panic("stemplates: no embedded templates found under temps/")
	}
	return idx
}

func WriteTemplateToFile(filePath string, tmpl *template.Template, data Data) {
	f, err := os.Create(filePath)
	if err != nil {
		panic(fmt.Errorf("failed to create file %s: %w", filePath, err))
	}
	defer f.Close()

	if err := tmpl.Execute(f, data); err != nil {
		panic(fmt.Errorf("failed to execute template on %s: %w", filePath, err))
	}
}

func WriteTemplateToFileSetting(filePath string, tmpl *template.Template, data ProjectSetting) {
	f, err := os.Create(filePath)
	if err != nil {
		panic(fmt.Errorf("failed to create file %s: %w", filePath, err))
	}
	defer f.Close()

	if err := tmpl.Execute(f, data); err != nil {
		panic(fmt.Errorf("failed to execute template on %s: %w", filePath, err))
	}
}

func WriteTemplateToFileModel(filePath string, tmpl *template.Template, data Model) {
	f, err := os.Create(filePath)
	if err != nil {
		panic(fmt.Errorf("failed to create file %s: %w", filePath, err))
	}
	defer f.Close()

	if err := tmpl.Execute(f, data); err != nil {
		panic(fmt.Errorf("failed to execute template on %s: %w", filePath, err))
	}
}

func WriteTemplateToFileRelation(filePath string, tmpl *template.Template, data Relationship) {
	f, err := os.Create(filePath)
	if err != nil {
		panic(fmt.Errorf("failed to create file %s: %w", filePath, err))
	}
	defer f.Close()

	if err := tmpl.Execute(f, data); err != nil {
		panic(fmt.Errorf("failed to execute template on %s: %w", filePath, err))
	}
}

func LoadTemplate(name string) *template.Template {
	path, ok := templatePaths[name]
	if !ok {
		panic(fmt.Errorf("stemplates: template %q not found (not embedded under temps/)", name))
	}
	tmplContent, err := TemplateFS.ReadFile(path)
	if err != nil {
		panic(fmt.Errorf("failed to read embedded template %s: %w", path, err))
	}
	tmpl, err := template.New(name).Funcs(FuncMap).Parse(string(tmplContent))
	if err != nil {
		panic(fmt.Errorf("failed to parse template %s: %w", path, err))
	}
	return tmpl
}

// CommonGoModReplace pins dependencies that have module-path mismatches or
// broken versions on the module proxy. Called once immediately after
// go mod init and before go mod tidy.
func CommonGoModReplace() {
	// github.com/semay-cli/flyway@v1.0.0 declares module path "flyway"
	// (no dot = invalid path in Go 1.17+). v0.0.3 has the correct path.
	if err := exec.Command("go", "get", "github.com/semay-cli/flyway@v0.0.3").Run(); err != nil {
		fmt.Printf("error pinning flyway: %v\n", err)
	}
}

func CommonCMDInit() {
	time.Sleep(2 * time.Second)
	// go get ./... resolves all packages under the module root (works even
	// when main.go lives under cmd/ rather than at the root).
	if err := exec.Command("go", "get", "./...").Run(); err != nil {
		fmt.Printf("error go get: %v \n", err)
	}
}

func CommonCMD() {

	time.Sleep(2 * time.Second)
	// running go mod tidy finally
	if err := exec.Command("go", "mod", "tidy").Run(); err != nil {
		fmt.Printf("error tidy: %v \n", err)
	}
	if err := exec.Command("go", "fmt", "./...").Run(); err != nil {
		fmt.Printf("error formating codes: %v \n", err)
	}
	// Best-effort import cleanup: prefer goimports when available (it also
	// removes unused / adds missing imports); otherwise go fmt above suffices.
	if _, err := exec.LookPath("goimports"); err == nil {
		_ = exec.Command("goimports", "-w", ".").Run()
	}
}

func CommonModInit(project_module string) {
	// running go mod tidy finally
	if err := exec.Command("go", "mod", "init", project_module).Run(); err != nil {
		fmt.Printf("error: %v \n", err)
	}
}
