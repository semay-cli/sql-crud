# scrud-v2 Templating & Generation Redesign — Proposal

Scope: improve the **generator** (`sql-crud`/`scrud-v2`) — its templates, data model, and file-emitter logic — so `fiber-install` (and `install`) emit an idiomatic Go layout. **Not** editing generated output projects directly; the layout change happens by changing what the generator writes.

This is a **proposal**, not yet applied. Sweeping edits start after you confirm the layout + how far to go (decisions A–F at the end).

---

## 1. Audit (current state, grounded)

**Install flow** (`manager/app_install_fiber.go` → `InstallSSOhAppFiber`): an ordered sequence of 42 `generate.Generate*` calls that `os.MkdirAll` + `LoadTemplate` + `WriteTemplateToFile*`. Each function is imperative and near-identical in shape; there is no declarative manifest mapping template → output path.

**Current output layout** (your `tree`): root-level infra packages (`cache`, `common`, `configs`, `crons`, `database`, `logs`, `manager`, `observe`, `pools`, `querybuilder`, `streaming`, `utils`) + `dist/` UI + `main.go` at root; inside `blue-admin/`, a strict horizontal layering (`controllers/`, `services/`, `repository/`, `models/`) producing ~25 controllers, ~22 repos, ~22 services, one file per (entity × layer) and one file per join permutation (`user_group`, `user_role`, `user_scope`, `group_scope`, `scope_resource`, …).

**Emitter** (`stemplates/temps.go`): `//go:embed temps` (now sub-organized after our Part-2 restructure) + a name→path index; 4 `WriteTemplateToFile*` variants typed by data scope (`Data`/`ProjectSetting`/`Model`/`Relationship`). No formatting pass; no `goimports`; overwrite-on-regen; no `// Code generated` markers.

**Data model** (`stemplates/data.go`): `Data`/`Model`/`Field`/`Relationship`/`ProjectSetting` are typed structs — good — but the **source** is ad-hoc: `curd_flag` is a `$`-joined string (`get$post$patch$put$otm$mtm`) and `rln_model` is `Model$type$table` strings, parsed with ignored errors and no length checks (review B5/B6). Globals (`RenderData`, `ProjectSettings`) + `os.Chdir` drive the CLI.

**Templates**: monolithic per-entity `.tmpl` files; no `{{define}}`/`{{template}}` partials; no generics base; framework/ORM variants duplicated by suffix; auth code scattered across `loginControl`, `loginControlFiber`, `loginRepository`, `loginService`, `authProviders`, `ldapProvider`, `oauthProvider`, `utilsApp`, `jwtUtils`.

**Pain points confirmed**: root clutter, horizontal layer explosion (~90 files in `blue-admin/`), boilerplate repetition, mixed concerns (`common`/`utils`/`dist` next to backend).

---

## 2. Proposed new generator template tree

Keep the domain subdirs from Part 2; evolve them so the generator tree **mirrors** the output tree for navigability, and add shared partials + generic bases.

```
stemplates/temps/
├── _partials/            # {{define}} snippets reused via {{template}}
│   ├── pagination.tmpl  filtering.tmpl  swagger.tmpl  errors.tmpl
│   ├── transaction.tmpl  bindvalidate.tmpl  listresponse.tmpl
├── _base/                # generic primitives emitted once into internal/platform/repo
│   ├── baserepo.tmpl     # generic CRUD repository (Go generics, _gen.go)
│   ├── baseservice.tmpl # generic service
│   └── basehandler.tmpl # generic handler helpers
├── cmd/
│   └── main.tmpl         # cmd/<project>/main.go  (was main.tmpl at root)
├── app/                  # internal/app — server wiring (was manager/)
│   ├── echo/server.tmpl  middleware.tmpl  migrate.tmpl  container.tmpl
│   └── fiber/server.tmpl middleware.tmpl  migrate.tmpl  container.tmpl
├── platform/             # internal/platform/* (was root-level infra)
│   ├── apperror/  (errors, errorMessages, errorCodes)
│   ├── httpx/     (common, commonitem, commonslice, jsonEcho, jsonFiber)
│   ├── config/    (config, config_test, env, projectEnv, testEnv)
│   ├── database/  (database, database_test)
│   ├── cache/      (cache, cacheRedis)
│   ├── logger/     (logs, zaplogger[Fiber], zaphelper, pools)
│   ├── observability/ (echoObserve/fiberObserve, prometheus[Fiber], promyml)
│   ├── querybuilder/ (querybuilder, querybuilder_test)
│   ├── streaming/  (streamOne/Two/Chunker/Json)
│   ├── worker/     (chron, tasks)
│   └── idgen/       (utilsSnowFlake, utilsBase64, utilsCsv, utilsEmail, utilsClient, utilsKeycloak)
├── modules/              # internal/modules/<app>/<entity>
│   ├── module.tmpl       # per-app module.go: SetupRoutes + dig providers (was setup.go)
│   ├── auth/             # the SSO realm module (consolidates login/oauth/ldap/jwt/client_credentials)
│   │   ├── handler.tmpl  service.tmpl  repository.tmpl  providers.tmpl  jwt.tmpl  module.tmpl
│   └── entity/           # per-entity family (rendered per model)
│       ├── handler.tmpl  service.tmpl  repository.tmpl  repository_test.tmpl
│       ├── model.tmpl    dto.tmpl  relations.tmpl  (consolidated join endpoints)
├── schema/               # declarative auth schemas → config.json (source of metadata)
│   ├── sso.tmpl  django.tmpl
└── sqlc/                 # sqlc db + schema (unchanged relative location)
```

The `_partials/` and `_base/` names start with `_` so `//go:embed temps` excludes them from the per-template index (they're `{{define}}` libraries / generic bases loaded explicitly, not standalone templates).

---

## 3. Proposed new target output tree (for `v2-pg`)

```
v2-pg/
├── cmd/
│   └── v2-pg/main.go                    # clean entrypoint (was root main.go)
├── internal/
│   ├── app/
│   │   ├── server.go                    # echo/fiber build+run (was manager/app.go)
│   │   ├── container.go                 # dig wiring (was globalFiberDig)
│   │   ├── middleware.go                # (was manager/middleware.go + zapmiddleware + adaptive)
│   │   └── migrate.go                   # (was manager/migration.go)
│   ├── platform/
│   │   ├── apperror/  httpx/  config/  database/  cache/  logger/
│   │   ├── observability/  querybuilder/  streaming/  worker/  idgen/
│   │   └── repo/                        # generic base repo/service (_gen.go) — NEW
│   └── modules/
│       └── blue_admin/
│           ├── module.go                # SetupRoutes + per-app dig providers (was setup.go)
│           ├── sqlc/db.go
│           ├── auth/                    # SSO realm module (realm login + client_credentials)
│           │   ├── handler.go service.go repository.go providers.go jwt.go module.go
│           ├── user/                    # one cohesive domain package per entity
│           │   ├── handler.go           # user CRUD + user-group/role/scope endpoints consolidated here
│           │   ├── service.go
│           │   ├── repository.go        # embeds generic base; adds custom queries + relations
│           │   ├── repository_test.go
│           │   ├── model.go
│           │   └── dto.go
│           ├── role/  group/  scope/  resource/  client/  app/  jwtsalt/   # same shape
│           └── (no more controllers/ services/ repository/ models/ buckets)
├── web/admin/dist/                      # embedded UI assets (was dist/sso_admin_ui)
├── configs/                             # .env files (kept at root — not Go)
├── db/migration/blue_admin/             # SQL migrations (unchanged)
├── go.mod  project.json  prometheus.yml
```

### Old → new mapping

| Current output | New output |
|---|---|
| `main.go` | `cmd/<project>/main.go` |
| `manager/{app,middleware,migration,zapmiddleware,adaptive,json}.go` | `internal/app/{server,container,middleware,migrate}.go` + `internal/platform/logger` |
| `common/{errors,error_messages,error_codes}` | `internal/platform/apperror` |
| `common/{common,common_item,common_slice,json,json_echo}` | `internal/platform/httpx` |
| `configs/` (Go) | `internal/platform/config` |
| `database/`, `cache/`, `observe/`, `querybuilder/`, `streaming/` | `internal/platform/{database,cache,observability,querybuilder,streaming}` |
| `logs/` + `pools/` | `internal/platform/logger` |
| `crons/` + `tasks/` | `internal/platform/worker` |
| `utils/{snowflake,base64,csv,email,apiclient,keycloak}` | `internal/platform/idgen` (+ `httpx` for apiclient) |
| `<app>/setup.go` | `internal/modules/<app>/module.go` |
| `<app>/controllers/<entity>_crud_controllers.go` + `<entity>_<rel>_controllers.go` | `internal/modules/<app>/<entity>/handler.go` (relations consolidated) |
| `<app>/services/<entity>_crud_svc.go` + `<entity>_<rel>_svc.go` | `internal/modules/<app>/<entity>/service.go` |
| `<app>/repository/<entity>_crud_repo.go` + `<entity>_<rel>_repo.go` + `_test.go` | `internal/modules/<app>/<entity>/{repository.go,repository_test.go}` |
| `<app>/models/<entity>.go` | `internal/modules/<app>/<entity>/model.go` |
| `<app>/{auth_ldap,auth_oauth,auth_providers,jwt_utils,utils,login_repo}.go` | `internal/modules/<app>/auth/{providers.go,jwt.go,repository.go,handler.go,service.go}` |
| `dist/sso_admin_ui/` | `web/admin/dist/` |

**Import paths change** accordingly, e.g. `{{.ProjectName}}/blue-admin/models` → `{{.ProjectName}}/internal/modules/blue_admin/user`, and `{{.ProjectName}}/common` → `{{.ProjectName}}/internal/platform/apperror` (+ `httpx`). This is the single biggest edit surface — every template's import block + every cross-package reference.

---

## 4. Emitter, data-model & pipeline changes

1. **Table-driven emitter.** Replace the 42 imperative `Generate*` functions with a declarative manifest: `{ TemplateStem, OutPathExpr(template-driven), DataScope, FrameworkVariant, ORMVariant, GenOrCustom }`. A single `emit(manifest, data)` loop + `os.MkdirAll` + render + `formatGo`. Adding a new artifact becomes one manifest row, not a new function.
2. **`goimports` guarantee.** Wrap every `.go` write with `formatGo(path)` using `golang.org/x/tools/imports.Process` (new generator dep). Fixes formatting and prunes/adds imports so templates can be loose about import lists. (Alternative: shell out to `goimports`/`gofmt` — heavier, env-dependent; I'd use the library.)
3. **Generic base repo/service** (`internal/platform/repo`, `_gen.go`). A `Repository[T]`/`Service[T]` with the standard CRUD + pagination + filtering. Each entity `repository.go` composes it and adds only custom queries, relation wiring, and validation. This is what collapses ~25 controllers + ~22 repos + ~22 services into one cohesive package per entity with a thin file each. (Biggest rewrite — see decision B.)
4. **Partials** (`_partials/`). `{{define "swagger"}}`, `{{define "pagination"}}`, `{{define "bindvalidate"}}`, `{{define "transaction"}}`, `{{define "errorresponse"}}`. Entity templates `{{template}}` them, killing the copy-paste across CRUD files.
5. **Typed metadata.** The structs are already typed; the **parsing** is the problem. Add a typed `config.json` shape (relations as objects, flags as booleans) and a **compatibility shim** that still accepts the old `curd_flag`/`rln_model` strings so existing configs keep working. Templates stop deriving booleans from `$`-split strings at runtime.
6. **Idempotent regen.** Generated boilerplate gets a `// Code generated by scrud-v2. DO NOT EDIT.` header and lives in `*_gen.go` (or a `gen/` subpackage); user-editable hooks live in `*_custom.go` / `hooks.go` and are **never overwritten** (emitter checks existence, skips). Safe to rerun `fiber-install` without losing business logic.
7. **Naming.** `handler.go` / `service.go` / `repository.go` / `repository_test.go` / `model.go` / `dto.go` per domain package. Relation endpoints consolidated into the owning entity (e.g. `user` owns user-group/user-role/user-scope in `user/handler.go`, not three separate files).

---

## 5. Trade-offs & decisions to confirm

- **A. `internal/modules/<app>/<entity>` vs `internal/domain/<entity>` (shared across apps).** Modules keeps per-app isolation + the Keycloak realm boundary we just built; `domain` shares entities across apps. **Recommend `modules`.**
- **B. How far to go.** Full generics collapse (Phase 3) is the largest rewrite and changes the generated runtime shape (composing a generic repo). Lower-risk stop point is Phase 2 (domain-grouped files, consolidated relations, renamed, no generics). **Recommend: Phase 1+2 now, Phase 3+4 after you've reviewed the output.** Confirm.
- **C. Add `golang.org/x/tools` to the generator's `go.mod`** (for in-process `goimports`). Confirm OK (only realistic alternative is shelling out to `goimports`).
- **D. Config compat.** Keep parsing old `curd_flag`/`rln_model` strings (compat shim) so existing `config.json` files still generate. **Recommend: yes, keep compat.** Confirm.
- **E. UI location.** Move `dist/sso_admin_ui` → `web/admin/dist` (idiomatic, `//go:embed` from there). Confirm or keep `dist/`.
- **F. Env files.** Keep `configs/.env*` at root (they're not Go). Confirm.

---

## 6. Phased execution & verification

Each phase ends with: generate into a throwaway test dir, then `go build ./...` + `go vet ./...` (always), and generated `repository_test.go` compile where the env allows.

- **Phase 1 — Layout + emitter + formatting (lowest risk, biggest "looks idiomatic" win).** New output tree, table-driven emitter with the old→new path mapping, `cmd/` + `internal/` relocation, `goimports` on every write. No generated-logic change — same code, new homes, clean formatting. *Verify: builds + vets.*
- **Phase 2 — Domain grouping + naming.** Per-entity `handler/service/repository/model/dto` packages; consolidate join endpoints into the owning entity; rename files. *Verify: builds + vets + tests compile.*
- **Phase 3 — Generics + partials.** Generic base repo/service + `{{define}}` partials; entity templates shrink to custom queries/relations/validation. *Verify: builds + vets + tests.*
- **Phase 4 — Typed metadata + idempotent regen.** Typed config shape + compat shim; `_gen.go`/`_custom.go` split + `DO NOT EDIT` markers; emitter skips custom files. *Verify: regen preserves a planted custom file.*

---

## 7. What I need to proceed

Confirm: **A** (modules vs domain), **B** (stop at Phase 2 vs continue to 3/4), **C** (add `x/tools` dep), **D** (keep config compat), **E** (UI to `web/admin/dist`), **F** (env at root).

On green light I start **Phase 1**, verify with a test generation + `go build`/`go vet`, then continue per phase with a checkpoint after each.
