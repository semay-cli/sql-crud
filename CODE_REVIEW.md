# sql-crud — Code Review

Scope: the generator itself — `main.go`, `manager/`, `generate/`, `stemplates/`, and the embedded `stemplates/temps/*.tmpl` templates (including the SSO/auth templates that produce a generated app such as `blue-admin`). Findings are grounded in specific files and line numbers. Severity is a rough guide, not a metric.

---

## 1. Architecture (what this is)

`sql-crud` is a Cobra CLI that scaffolds modular, multi-app Go backends (Echo or Fiber) from JSON model specs (`config.json` per app, tracked globally in `project.json`).

- `manager/` — the CLI layer. Each file registers Cobra subcommands in `init()` against the root `goFrame`. It owns flag parsing, working-directory switching, and calling `generate.*`.
- `generate/` — pure scaffolding. Each function loads one or more templates via `stemplates.LoadTemplate(name)`, `os.MkdirAll`s output dirs, and writes rendered files via `stemplates.WriteTemplateToFile*` (typed by data scope: `Data`, `ProjectSetting`, `Model`, `Relationship`).
- `stemplates/` — the templating engine + data model. `temps.go` embeds `stemplates/temps/*.tmpl` with `//go:embed` and renders them. `data.go` defines the `Data`/`Model`/`Field`/`Relationship`/`ProjectSetting` structs and the `config.json`→`RenderData` decode. `random_data.go` defines `FuncMap` (case converters, SQL-type mapping, random fixture generators) exposed to every template.

Two overlapping "app" concepts exist and should not be conflated:

1. **Generated sub-applications** (compile-time / structural tenancy): `project.json` tracks `app_names`; each app is a self-contained Go sub-package with its own `config.json`, `setup.go`, `models/`, `repository/`, `services/`, `controllers/`, plus per-app `dig` DI bindings and a per-app Postgres schema (Flyway `WithSchema(appName)`, `search_path = appName`) wired in `globalEchoDig.tmpl`.
2. **The `App` data model** (runtime / data-level tenancy — the actual Keycloak realm): inside `sso.tmpl`, `App` is a first-class model and `User`/`Group`/`Role`/`Client` all carry `AppID` FK → `apps(id) ON DELETE SET NULL`. The JWT `UserClaim` includes `AppID` (`utilsApp.tmpl`). Login can target an `app_id` (`loginControl.tmpl`), the OAuth `state` carries `app_id` (`oauthProvider.tmpl`), and `findOrProvisionUser` assigns auto-provisioned users to that App (`authProviders.tmpl`).

So concept (1) is the project/compile-time decomposition; concept (2) is the runtime/data tenant boundary — the Keycloak "realm".

---

## 2. Strengths

- **Defense-in-depth auth design.** The same error is returned for "no such user" and "wrong password" to prevent email enumeration (`loginRepository.tmpl`, `invalidCredentials`). LDAP re-binds *as* the user DN so passwords are never compared locally (`ldapProvider.tmpl`). OAuth/OIDC verifies the ID token and rejects unverified emails (`oauthProvider.tmpl`). The OAuth `state` is stateless, HMAC-signed, and short-lived (5 min) — no server-side session store, and it deliberately uses a dedicated `STATE_SECRET` rather than reusing `JwtSalt`.
- **JWT salt rotation.** `ParseJWTToken` accepts either `SaltA` or `SaltB`, so access tokens survive one rotation (`utilsApp.tmpl`); `JWTSaltUpdate` rolls `SaltB ← SaltA`, `SaltA ← new`.
- **Pluggable external identity.** `authProviders.tmpl` defines a clean `AuthProvider`/`ExternalIdentity` abstraction; local, LDAP, and OAuth all converge on `findOrProvisionUser` → `CreateJWTToken`, so the claim shape is identical regardless of how the user authenticated.
- **Per-app DB isolation.** `globalEchoDig.tmpl` registers a named DB bundle per app (`dig.Name("<app>_db")`) and runs Flyway migrations per app with `search_path = appName` — real schema-level tenant isolation.
- **Generated runtime quality.** Prefork master/worker with `SO_REUSEPORT` raw-socket handoff, pooled JSON serializers, OTel tracing, Prometheus, zap structured auth-event logging with attempt metrics (`observe.RecordAuthAttempt`).

---

## 3. Bugs and correctness issues

| # | Severity | Location | Issue |
|---|----------|----------|-------|
| B1 | **High** | `generate/dockgit.go` `AppServiceFrame` | Calls `LoadTemplate("service.tmpl")`, which reads `temps/service.tmpl.tmpl`. No such file exists → `LoadTemplate` panics. The function is effectively dead and will crash any caller. Either delete it or create `service.tmpl` and call `LoadTemplate("service")`. |
| B2 | **High** | `stemplates/temps/jwtUtils.tmpl` | Cache-key mismatch on rotation. `JWTSaltUpdate` deletes `"blue_admin\t_salt:1"` (note the literal **tab** in the string), while `GetJwtSalt` sets/reads `"blue_admin_salt:1"`. The `Delete` targets the wrong key, so rotation **never invalidates the cached salt** — workers keep signing with the old salt until the cache entry naturally expires/restarts. Fix the tab typo. |
| B3 | **High** | `stemplates/temps/loginRepository.tmpl` | Local `Login(email, password, ctx)` looks the user up **by email globally** and ignores `AppID`. The `App` model is meant to be a realm, but a user created in realm A can authenticate against realm B with the same email. Realm isolation is unenforced for the primary login path. (Addressed in Part 3.) |
| B4 | Medium | `stemplates/temps/loginRepository.tmpl` | Comment claims "remove sensitive info" before caching, but `safeUser := *user` copies the **password hash** into the cache (`s.Cache.Set(cacheKey, &safeUser)`). Password hashes live in the in-memory cache under `user:login:<email>`. Zero the `Password` field before caching. |
| B5 | Medium | `stemplates/data.go` `initializeFieldsAndRelationships` | `cf := strings.Split(field.CurdFlag, "$")` then indexes `cf[0..3]` with no length check. A `config.json` with a malformed `curd_flag` (fewer than 4 parts) panics with index-out-of-range. Validate or guard. |
| B6 | Medium | `stemplates/data.go` | `field.Get, _ = strconv.ParseBool(cf[0])` ignores the error. A typo like `"fasle$..."` (which exists twice in `django.tmpl`, User.Groups/User.Permissions) silently yields `false` with the error swallowed. Surface bad flags. |
| B7 | Medium | `stemplates/temps/django.tmpl` | Two `curd_flag` values are spelled `"fasle$false$false$false$false$true"` (User `Groups` and `Permissions`). ParseBool fails and the flags silently default. Happens to be harmless here (intended first flag is `false`) but it is a real typo masking a validation gap (see B6). |
| B8 | Medium | `generate/app.go` `GenerateFiberAppMiddleware` | Body is fully commented out — the function is a no-op. Callers (`app_install_fiber.go`) invoke it expecting Fiber app middleware; they silently get none. Either implement or remove the call sites. |
| B9 | Medium | `stemplates/temps/utilsApp.tmpl` / `generate/utilsApp.go` | Inverted naming: `utilsApp.tmpl` → `repository/jwt_utils.go` (the `UserClaim`/`CreateJWTToken`/`ParseJWTToken` code), and `jwtUtils.tmpl` → `repository/utils.go` (the `GenerateRandomString`/`JWTSaltUpdate`/`GetJwtSalt` code). The template names are the inverse of the file names they produce. Rename for clarity. |
| B10 | Low | `manager/basic.go` `handleAppInitialization` | Ignores errors from `os.Mkdir` and `os.Chdir`. If the dir already exists or creation fails, the subsequent `Chdir` fails silently and generation writes to the wrong location. |
| B11 | Low | `stemplates/temps.go` `CommonCMD`/`CommonCMDInit` | Uses `time.Sleep(2 * time.Second)` to "wait" for the filesystem, and ignores `exec.Command` errors (only `Printf`). Sleeping is not synchronization; command failures are not surfaced to the user as non-zero exits. |
| B12 | Low | `stemplates/temps.go` `LoadTemplate` | Panics on a missing template. Combined with B1, any unknown template name crashes the CLI with a stack trace instead of a clean error. |
| B13 | Low | `stemplates/temps/loginControl.tmpl` | `LoginPost.Email` is validated `min=6,max=32`. `max=32` rejects legitimate long email addresses (RFC allows up to 254). Raise the ceiling. |
| B14 | Low | `stemplates/data.go` `CommonProjectName` | Defaults `authAppName` to `"blue-admin"`, while the `init` command help text says the auth app "defaults to admin_app". Inconsistent default + documentation. |
| B15 | Low | `manager/models..go` | Filename has a double dot (`models..go`). Cosmetic, but it breaks the usual `models.go` convention and is easy to mis-reference. |

---

## 4. Security considerations

- **Auto-provisioning on first external login** (`authProviders.tmpl` `findOrProvisionUser`): any holder of a valid LDAP/OAuth identity is auto-provisioned into the specified realm with an unusable random local password. Keycloak by default requires explicit import/provisioning. This is a deliberate "link-by-email" policy and is reversible via CRUD, but it means a valid external identity grants realm access with no admin gate. Document it loudly, or gate it behind a config flag.
- **`STATE_SECRET` not validated.** `globalEchoDig.tmpl` validates LDAP/Google/Microsoft client-config completeness but never checks `STATE_SECRET`. If unset, `signState` HMACs with an empty key — still signatures, but trivially forgeable OAuth `state`. Add a startup check.
- **Password hashes in cache** (B4) — sensitive data resting in the process cache longer than necessary.
- **JWT secret in DB.** `JwtSalt` stores signing secrets as plaintext TEXT columns in a single row (`id=1`). Acceptable for a generated starter, but for production prefer a secrets manager / env-held key. Rotation is good; storage location is the weak point.

---

## 5. Maintainability and Go-idiom gaps

- **114 templates in one flat directory** (`stemplates/temps/`). No grouping by concern; hard to navigate; framework/ORM variants are only distinguishable by suffix (`...Fiber`, `...-sqlc`). (Restructured in Part 2.)
- **Eight orphan templates** never referenced by any `LoadTemplate` call: `bigCache.tmpl`, `commonScan.tmpl`, `globalEchoApp.tmpl`, `model-sqlc-dto.tmpl`, `pageFormv2.tmpl`, `rabbit.tmpl`, `sqlcquery.tmpl`, `sqlcyaml.tmpl`. Dead weight that invites confusion (some are referenced only in commented-out code, e.g. `globalEchoApp`/`sqlcyaml` in `generate/app.go`, `sqlc.go`). Remove or explicitly archive.
- **Pervasive `panic` instead of `error`.** `os.MkdirAll(...)`→`panic`, `LoadTemplate`→`panic`, write helpers→`panic`. A CLI should return errors so Cobra can print them; panics dump stack traces on routine user errors (missing template, bad config).
- **Global mutable state.** `stemplates.RenderData` and `stemplates.ProjectSettings` are package globals mutated by every command, and the CLI drives logic with `os.Chdir` between commands. This couples commands to execution order and working directory, and makes them unsafe for any concurrent or programmatic use.
- **Repetitive generator functions.** Most `generate/*` follow the same `MkdirAll → LoadTemplate → WriteTemplateToFile*` shape, often duplicated for Echo vs Fiber and GORM vs SQLC. A small table-driven helper (template name → output path → data scope) would cut the duplication and make the generator map explicit.
- **No tests for the generator.** `generate/`, `stemplates/`, `manager/` have no `_test.go` files. At minimum, snapshot-test template rendering for a known `config.json` and assert all `LoadTemplate` names resolve (this would have caught B1 immediately).
- **Overwrite-only generation.** Rerunning a command clobbers target files with no merge or diff prompt. Documented in the README, but risky for users who hand-edit generated code.

---

## 6. SSO / realm model — specific gaps for "App = Keycloak realm"

The SSO schema (`sso.tmpl`) already models `App`, `User`, `Client`, `Group`, `Role`, `Scope`, `Resource`, `JwtSalt` with `AppID` FKs — the bones of a realm. What is missing for genuine Keycloak-realm behavior:

1. **Realm-scoped login is not enforced** (B3). Local `Login` ignores `AppID`; the realm boundary is decorative for the main path. LDAP/OAuth pass `app_id` only for *provisioning*, not for *validating membership*.
2. **No client authentication flow.** `Client` is a CRUD entity with no secret and no token grant. In Keycloak, clients authenticate (client-credentials grant) and receive tokens scoped to the realm. Currently only *users* can log in.
3. **`App` owns Users/Clients/Roles only via FK, not via relation fields.** `App` declares `Groups []Group` (otm) but no `Users`/`Clients`/`Roles` relation fields, so the generated `App` repository can't preload a realm's members — you can't list "all users in realm X" through the App model. For a realm-management UX this is a gap.
4. **JWT issuer is hardcoded** to `"Blue Admin"` (`utilsApp.tmpl`). Tokens are not stamped with the realm, so a consumer can't tell which realm issued a token from the `iss` claim.

Parts 2 and 3 of this task address (2)/(1)/(4) and the folder structure.

---

## 7. Recommended action order

1. Fix the high-severity bugs first: B1 (broken `AppServiceFrame`), B2 (salt-cache tab typo), B3 (realm-scoped login) — B3 is implemented in Part 3.
2. Add generator tests that assert every `LoadTemplate` name resolves; this prevents a whole class of B1/B12 regressions.
3. Replace `panic` with returned errors in the generate/stemplates layer.
4. Re-run the restructure (Part 2) and keep the orphan-template list pruned.

---

## 8. Files most worth attention

- `stemplates/data.go` — data model + parsing (B5, B6, global-state coupling).
- `stemplates/temps.go` — embed + render + CLI post-commands (B11, B12).
- `stemplates/temps/loginRepository.tmpl` — login path (B3, B4).
- `stemplates/temps/jwtUtils.tmpl` — salt rotation/cache (B2).
- `stemplates/temps/sso.tmpl` — the realm schema (realm gaps §6).
- `generate/dockgit.go` — broken `AppServiceFrame` (B1).
- `manager/basic.go` — orchestration + error handling (B10).
