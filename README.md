# SQL-CRUD

`sql-crud` is a Go CLI for scaffolding modular SQL backend projects from JSON metadata. It generates application structure, models, SQLC/GORM-oriented service layers, Echo or Fiber controllers, database wiring, caching helpers, observability setup, migrations, Swagger docs, and an optional SSO admin UI.

The current CLI is implemented with Cobra in the `manager` package. Templates are embedded from the `stemplates/temps/` tree (organized into domain subdirectories) and rendered through the `stemplates` package.

## Features

- Project and app scaffolding for multi-app Go backends.
- Echo and Fiber app setup, middleware, routing, logging, tracing, and Prometheus templates.
- Model, repository, service, controller, relationship, migration, and test template generation.
- SQLC-oriented generation for schemas, queries, repositories, DTO mapping, and services.
- GORM model templates and database connection templates for MySQL, PostgreSQL, and SQLite.
- Shared generated utilities for config, cache, query building, JSON responses, streaming, validation, tasks, Docker, HAProxy, and service files.
- Built-in SSO/auth app bootstrap with admin UI assets.

## Install

```bash
go install github.com/semay-cli/sql-crud@latest
```

If you are working from this repository:

```bash
go build -o scrud .
./scrud --help
```

## Quick Start

Create a new Echo-based SSO project:

```bash
mkdir my-api
cd my-api
sql-crud install -u <github-user> -p my-api -a blue-admin
```

Create a new Fiber-based SSO project:

```bash
mkdir my-api
cd my-api
sql-crud fiber-install -u <github-user> -p my-api -a blue-admin
```

The install commands initialize `go.mod`, write `project.json`, generate the manager/main/config/database/common/logging/tracing files, create the auth app, generate SQLC models/services/controllers, add the SSO login flow, generate app/global framework wiring, copy the admin UI, run Swagger generation, and finish with `go get -u .`, `go mod tidy`, and `go fmt ./...`.

After generation, configure your environment files under `configs/`, then run the generated app commands:

```bash
go run main.go migrate -t create -e dev -a blue-admin
go run main.go migrate -a blue-admin
go run main.go superuser
go run main.go run --env=dev
```

The generated admin UI is served at:

```text
http://localhost:<port>/admin/
```

Swagger docs are generated per app at:

```text
http://localhost:<port>/<app_name>/docs/
```

App names that contain `-` are converted to `_` in generated Swagger package paths where needed.

## Generated Project Shape

A typical generated project looks like this:

```text
my-api/
├── main.go
├── project.json
├── configs/
│   ├── .env
│   └── .dev.env
├── manager/
│   ├── app.go
│   ├── manager.go
│   ├── middleware.go
│   └── migrate.go
├── common/
├── querybuilder/
├── database/
├── cache/
├── logs/
├── observe/
├── tasks/
├── dist/
└── blue-admin/
    ├── config.json
    ├── setup.go
    ├── middleware.go
    ├── controllers/
    ├── models/
    ├── repository/
    ├── services/
    ├── database/
    ├── docs/
    └── tasks/
```

Each app has its own `config.json`, generated models, repositories, services, controllers, setup file, middleware, and docs. Shared concerns such as config loading, database sessions, cache, logs, observability, and global app startup live outside the app folder.

## Metadata Files

### `project.json`

`project.json` tracks the Go module, registered apps, active app, auth app, and auth type.

```json
{
  "project_name": "github.com/example/my-api",
  "app_names": ["blue-admin"],
  "current_app_name": "blue-admin",
  "back_tick": "`",
  "auth_app_name": "blue-admin",
  "auth_app_type": "sso",
  "models": []
}
```

### `config.json`

Each app-level `config.json` drives model, relation, service, controller, SQLC, and API client generation.

```json
{
  "project_name": "github.com/example/my-api",
  "app_name": "blue-admin",
  "models": [
    {
      "name": "Group",
      "table_name": "groups",
      "search_fields": ["name", "description"],
      "get_one_fields": ["id"],
      "rln_model": ["User$mtm$user_groups"],
      "fields": [
        {
          "name": "ID",
          "type": "string",
          "db_type": "TEXT",
          "annotation": "gorm:\"primaryKey\" json:\"id,omitempty\"",
          "curd_flag": "true$false$false$true$false$false"
        },
        {
          "name": "Name",
          "type": "string",
          "db_type": "TEXT",
          "annotation": "gorm:\"not null;unique\" json:\"name,omitempty\"",
          "curd_flag": "true$true$true$true$false$false"
        }
      ]
    }
  ]
}
```

`curd_flag` is parsed as:

```text
get$post$patch$put$one-to-many$many-to-many
```

Relationships in `rln_model` use:

```text
ModelName$relation_type$table_name
```

Supported relation type values in the current parser are `mtm`, `otm`, and `mto`.

## CLI Commands

Run `sql-crud --help` for the full Cobra help. The current manager package registers these commands:

| Command | Purpose |
| --- | --- |
| `install` | Generate an Echo SSO/auth project with admin UI. |
| `fiber-install` | Generate a Fiber SSO/auth project with admin UI. |
| `ui` | Copy the embedded React SSO admin UI dist files into the generated project. |
| `init` | Initialize a module and optionally create an app folder/auth schema. |
| `config` | Regenerate config templates and environment files for registered apps. |
| `basic` | Generate selected shared structures such as db, logs, tasks, service files, tracer, config, migration, SQLC, API client, cron, or UI. |
| `models` | Generate app models from `config.json`; use `--orm` for SQLC-oriented model generation. |
| `service` | Generate app services; use `--orm sqlc` for SQLC services. |
| `controller` | Generate app controllers; use `--frame fiber` for Fiber controllers, otherwise Echo controllers are generated. |
| `echo` | Generate Echo app middleware/setup for an app, or global Echo manager wiring with `--global`. |
| `fiber` | Generate Fiber app middleware/setup for an app, or global Fiber manager wiring with `--global`. |
| `test` | Generate basic Echo CRUD endpoint coverage templates for an app. |

Common flags:

```bash
sql-crud install -u <github-user> -p <project-name> -a <auth-app>
sql-crud fiber-install -u <github-user> -p <project-name> -a <auth-app>
sql-crud init -n github.com/<user>/<project> -a <app-name> -p <auth-app> -t sso
sql-crud models -a <app-name> -c config.json
sql-crud models -a <app-name> -c config.json --orm
sql-crud service -a <app-name> -o sqlc
sql-crud controller -a <app-name> -f fiber
sql-crud echo -a <app-name>
sql-crud echo --global
sql-crud fiber -a <app-name>
sql-crud fiber --global
sql-crud basic -t db
sql-crud basic -t sqlc -a <app-name>
sql-crud basic -t api -a <app-name>
```

## Package Notes

### `manager`

The `manager` package owns the CLI. It registers Cobra commands, reads flags, initializes `project.json`, switches into app directories, loads app configs, and calls generation functions.

Important behavior:

- `install` generates the Echo SSO app.
- `fiber-install` generates the Fiber SSO app.
- `runSwagInitForApps` runs `swag init` for every registered app.
- `handleAppDirectoryAndLoadConfig` changes into the app directory before loading that app's `config.json`.
- Most generation commands overwrite their target files.

### `stemplates`

The `stemplates` package owns template data and rendering.

- `TemplateFS` embeds the whole `stemplates/temps/` tree via `//go:embed temps`. Templates are grouped into domain subdirectories (`core`, `config`, `database`, `models`, `services`, `controllers`, `framework/echo`, `framework/fiber`, `observability`, `logging`, `common`, `streaming`, `auth`, `apiclient`, `pages`, `test`, `deploy`, `utils`). `LoadTemplate` resolves a template by its file stem regardless of subdirectory via a name→path index built at package init.
- `LoadTemplate` loads templates with the shared function map.
- `WriteTemplateToFile*` functions render project, app, model, and relationship templates.
- `LoadData` decodes app `config.json` into `RenderData`.
- `InitProjectJSON` decodes `project.json` into `ProjectSettings`.
- Helper functions normalize names, generate random test values, map Go types to SQL types, and expose template functions.

### `generate`

The `generate` package maps each generation feature to one or more templates. It writes files for models, SQLC assets, services, controllers, configs, database sessions, cache, logs, tracing, migrations, app setup, UI client helpers, and tests.

## Environment And Database

Generated config uses `configs/.env` plus an environment-specific file such as:

```text
configs/.dev.env
configs/.staging.env
configs/.production.env
```

The generated database template selects a driver from app-prefixed environment values and supports MySQL, PostgreSQL, and SQLite. For SQLite on Windows, enable CGO before running migrations:

```bash
set CGO_ENABLED=1
```

## Notes And Caveats

- Generated files are overwritten when you rerun the relevant generation command.
- The install flow expects `swag` to be available if you want Swagger docs generated successfully.
- The generated auth admin UI is tied to the SSO auth app flow.
- Relationship test generation is still limited compared with CRUD coverage.
- Some command help text still says Echo in Fiber-related flags; check the command name and `--frame` value for the actual framework target.
- JSON-heavy model fields may need manual service customization after generation.

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE).
