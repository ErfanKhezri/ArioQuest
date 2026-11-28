# Graph Report - ArioQuest  (2026-10-29)

## Corpus Check
- 195 files · ~72,002 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 1542 nodes · 4418 edges · 72 communities (56 shown, 16 thin omitted)
- Extraction: 98% EXTRACTED · 2% INFERRED · 0% AMBIGUOUS · INFERRED: 82 edges (avg confidence: 0.85)
- Token cost: 106,123 input · 0 output

## Community Hubs (Navigation)
- App Shell & UI Components
- Code Editor Themes
- Backend Server & Auth Model
- Request Runner & Transports
- Backend CI Workflow
- Ario Mascot Moods
- Backend API Docs
- Tauri HTTP Command
- Release Workflow
- Expect Chain Words
- Editor Dependencies
- Demo Banner & Icons
- Login Card & Auth Client
- Auth Service & Repository
- Tauri gRPC State
- i18n Setup
- Method Badges & Demo Fragments
- Auth HTTP Handlers
- cURL Parser
- gRPC Invoke (Rust)
- Website Deploy Workflow
- Response Views & Vitest
- Assertion Engine
- Website Actions & i18n
- Auth Handler Tests
- Collection Tree
- Core Request Types
- Website Motion & Hero
- gRPC Schema (Rust)
- Proto File Loading
- Package Dev Dependencies
- gRPC Transport (Rust)
- Windows Installer Workflow
- Tauri Config
- Nav Rail & Toaster
- Script Sandbox
- Collection Importers
- TypeScript Config
- gRPC Codec (Rust)
- Expect Assertions
- Backend Test Helpers
- npm Scripts
- Key-Value Editor
- App Icons
- gRPC Reflection
- Auth Test Client
- HTTP Method Badges
- Website App Sections
- ESLint Config
- Body Editor
- Node TS Config
- Expect Deep Equality
- Tauri Storage Command
- Build Tooling Deps
- Tauri App Info
- React Entry Point
- Prettier Config
- Website TS Config
- Tauri Capabilities
- Backend Test Clock
- Expect Type Checks
- Backend Deploy Script
- Vite Env Types
- Website Deploy Script
- Cargo Package
- Go Module

## God Nodes (most connected - your core abstractions)
1. `cn()` - 100 edges
2. `t` - 84 edges
3. `useWorkspace` - 81 edges
4. `Icon()` - 75 edges
5. `Expectation` - 67 edges
6. `react` - 55 edges
7. `react-i18next` - 52 edges
8. `Ario()` - 51 edges
9. `IconButton()` - 35 edges
10. `uid()` - 34 edges

## Surprising Connections (you probably didn't know these)
- `Service` --conceptually_related_to--> `Community 19: Auth Service & Repository`  [EXTRACTED]
  backend/internal/auth/service.go → graphify-out/memory/query_20261029_075128_ebc66158_explain_authservice.md
- `Q: Explain AuthService` --references--> `Service`  [EXTRACTED]
  graphify-out/memory/query_20261029_075128_ebc66158_explain_authservice.md → backend/internal/auth/service.go
- `Q: Explain AuthService` --references--> `NewService()`  [EXTRACTED]
  graphify-out/memory/query_20261029_075128_ebc66158_explain_authservice.md → backend/internal/auth/service.go
- `Ario robot icon (app favicon)` --conceptually_related_to--> `Ario mascot`  [INFERRED]
  public/ario.svg → README.md
- `Ario robot icon (website favicon)` --conceptually_related_to--> `Ario mascot`  [INFERRED]
  website/public/ario.svg → README.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Backend pull-based deploy pipeline** — backend_readme_pull_based_deploy, backend_readme_systemd_units, backend_readme_health_endpoint [EXTRACTED 1.00]
- **Account auth flow (endpoints, tokens, users/sessions tables, RequireUser)** — backend_readme_auth_endpoints, backend_readme_bearer_token_sessions, backend_readme_users_table, backend_readme_sessions_table, backend_readme_require_user_middleware [INFERRED 0.85]
- **Auth session lifecycle (start, authenticate, sign out)** — auth_service_startsession, auth_service_authenticate, auth_service_signout, auth_repository [EXTRACTED 1.00]
- **Handler -> Service -> Repository layering** — auth_handler, auth_service, auth_repository [EXTRACTED 1.00]
- **Tauri App Icon Set (same robot logo at multiple sizes)** — src_tauri_icons_128x128_2x_appicon, src_tauri_icons_32x32_appicon, src_tauri_icons_square107x107logo_appicon, src_tauri_icons_square142x142logo_appicon, src_tauri_icons_square150x150logo_appicon, src_tauri_icons_square284x284logo_appicon, src_tauri_icons_square30x30logo_appicon, src_tauri_icons_square44x44logo_appicon, src_tauri_icons_square71x71logo_appicon, src_tauri_icons_square89x89logo_appicon [INFERRED 0.95]

## Communities (72 total, 16 thin omitted)

### Community 0 - "App Shell & UI Components"
Cohesion: 0.05
Nodes (113): @tauri-apps/plugin-dialog, App(), NavRail(), StatusBar(), CodeEditor(), Button(), ButtonProps, Size (+105 more)

### Community 1 - "Code Editor Themes"
Cohesion: 0.06
Nodes (68): @codemirror/autocomplete@^6.20.3, @codemirror/state@^6.7.6, @codemirror/view@^6.43.14, @codemirror/autocomplete, @codemirror/state, @codemirror/view, CodeEditorProps, EditorLanguage (+60 more)

### Community 2 - "Backend Server & Auth Model"
Cohesion: 0.07
Nodes (19): FieldError, Session, SignInInput, SignUpInput, userContextKey, loadConfig(), main(), newRouter() (+11 more)

### Community 3 - "Request Runner & Transports"
Cohesion: 0.09
Nodes (38): runExtractions(), describeGrpc(), invokeGrpc(), PreparedGrpcCall, prepareGrpcCall(), requireDesktop(), base64ToBytes(), buildBody() (+30 more)

### Community 4 - "Backend CI Workflow"
Cohesion: 0.05
Nodes (41): cancel-in-progress, group, run, CGO_ENABLED, GH_REPO, GH_TOKEN, GOARCH, GOOS (+33 more)

### Community 5 - "Ario Mascot Moods"
Cohesion: 0.10
Nodes (36): ArioMood, GRPC_SERVER_ERRORS, moodForGrpcStatus(), moodForHttpStatus(), moodTextClass, LanguageSwitch(), statusTextClass(), features (+28 more)

### Community 6 - "Backend API Docs"
Cohesion: 0.06
Nodes (35): ArioQuest API (Go + SQLite backend), Auth endpoints (/auth/sign-up, sign-in, sign-out, /me), Bearer token sessions (30 days), ARIO_ADDR / ARIO_DB / ARIO_CORS_ORIGINS settings, JSON error format (code, error, field), /health endpoint, platform/httpx (JSON helpers, errors, CORS), migrations.go (schema migrations) (+27 more)

### Community 7 - "Tauri HTTP Command"
Cohesion: 0.08
Nodes (20): build_multipart(), cancel_request(), clear_cookies(), decode_base64(), encode_form(), execute(), HttpBody, Binary (+12 more)

### Community 8 - "Release Workflow"
Cohesion: 0.05
Nodes (37): run, prerelease, version, jobs, release, name, on, push (+29 more)

### Community 10 - "Editor Dependencies"
Cohesion: 0.08
Nodes (34): dependencies, @codemirror/commands@^6.11.1, @codemirror/lang-html@^6.4.12, @codemirror/lang-javascript@^6.2.5, @codemirror/lang-json@^6.0.2, @codemirror/lang-xml@^6.1.0, @codemirror/language@^6.13.1, @lezer/highlight@^1.2.5 (+26 more)

### Community 11 - "Demo Banner & Icons"
Cohesion: 0.15
Nodes (22): motion, react, react-i18next, DemoBanner(), RailButton(), sections, directional, Icon() (+14 more)

### Community 12 - "Login Card & Auth Client"
Cohesion: 0.12
Nodes (26): NavRailProps, Tabs(), FieldError(), FieldName, LoginCard(), LoginCardProps, Mode, ApiError (+18 more)

### Community 13 - "Auth Service & Repository"
Cohesion: 0.16
Nodes (12): Repository, Service, SQLiteRepository, User, UserFromContext(), readUser(), hashToken(), NewService() (+4 more)

### Community 14 - "Tauri gRPC State"
Cohesion: 0.12
Nodes (8): grpc_describe(), grpc_invoke(), GrpcInvokePayload, resolve_pool(), SchemaSource, Protos, Reflection, AppState

### Community 15 - "i18n Setup"
Cohesion: 0.14
Nodes (18): i18next@^26.5.2, i18next, languages, CustomTypeOptions, i18next, applyDocumentLanguage(), initialLanguage(), isLanguage() (+10 more)

### Community 16 - "Method Badges & Demo Fragments"
Cohesion: 0.15
Nodes (22): labels, MethodBadge(), MethodBadgeProps, methodClasses, methodTextClasses, Fragment(), JSON_COLORS, JsonLine() (+14 more)

### Community 17 - "Auth HTTP Handlers"
Cohesion: 0.17
Nodes (14): Handler, sessionResponse, signInRequest, signUpRequest, userResponse, NewHandler(), newSessionResponse(), writeError() (+6 more)

### Community 18 - "cURL Parser"
Cohesion: 0.16
Nodes (23): encodeDataUrlencode(), FLAG_WITH_VALUE, looksLikeCurl(), looksLikeJson(), nameFromUrl(), parseCurl(), prettyJson(), safeDecode() (+15 more)

### Community 19 - "gRPC Invoke (Rust)"
Cohesion: 0.18
Nodes (10): metadata_to_vec(), build_request(), code_name(), Collected, find_method(), GrpcResponse, invoke(), InvokeOptions (+2 more)

### Community 20 - "Website Deploy Workflow"
Cohesion: 0.08
Nodes (24): concurrency, cancel-in-progress, group, GH_REPO, GH_TOKEN, jobs, publish, name (+16 more)

### Community 21 - "Response Views & Vitest"
Cohesion: 0.12
Nodes (20): vitest@^5.0.3, vitest, grpcResponseView(), headerRecord(), httpResponseView(), responseView, ScriptContext, response (+12 more)

### Community 22 - "Assertion Engine"
Cohesion: 0.18
Nodes (21): actualValue(), assertionOperators, assertionSources, compare(), contains(), describeAssertion(), evaluateAssertion(), ExtractedValue (+13 more)

### Community 23 - "Website Actions & i18n"
Cohesion: 0.19
Nodes (21): Actions(), DownloadButton(), GitHubButton(), GitHubMark(), StarIcon(), TryOnlineButton(), DemoLink(), LanguageMenu() (+13 more)

### Community 24 - "Auth Handler Tests"
Cohesion: 0.22
Nodes (20): TestMeReturnsSignedInUser(), TestMeWithoutTokenReturns401(), TestMeWithUnknownTokenReturns401(), TestSignInWithCorrectPassword(), TestSignInWithWrongPasswordReturns401(), TestSignOutEndsSessionOverHTTP(), TestSignUpDuplicateEmail(), TestSignUpInvalidInput() (+12 more)

### Community 25 - "Collection Tree"
Cohesion: 0.16
Nodes (23): ImportResult, NativeExport, Collection, Environment, HistoryEntry, KeyValue, ProtoFile, ProtoSet (+15 more)

### Community 26 - "Core Request Types"
Cohesion: 0.11
Nodes (21): ApiRequest, AssertionOperator, AssertionSource, AuthConfig, AuthType, CollectionItem, ExtractionSource, FileData (+13 more)

### Community 27 - "Website Motion & Hero"
Cohesion: 0.14
Nodes (20): ease, group, inView, press, rise, sleep(), FinalCta(), moodFor() (+12 more)

### Community 28 - "gRPC Schema (Rust)"
Cohesion: 0.18
Nodes (13): builds_templates_for_every_field_kind(), describe(), field_template(), GrpcMethod, GrpcSchema, GrpcService, INTERNAL_SERVICES, kind_template() (+5 more)

### Community 29 - "Proto File Loading"
Cohesion: 0.16
Nodes (12): cache_key(), cache_key_ignores_order(), canonicalize(), compile(), compiles_files_with_nested_imports_and_well_known_types(), describe_error(), file(), MemoryResolver (+4 more)

### Community 30 - "Package Dev Dependencies"
Cohesion: 0.09
Nodes (22): devDependencies, eslint@^10.11.0, @fontsource-variable/inter@^5.3.0, motion@^14.2.0, prettier@^3.9.9, prettier-plugin-tailwindcss@^0.8.1, tailwindcss@^4.3.3, @tailwindcss/vite@^4.3.3 (+14 more)

### Community 31 - "gRPC Transport (Rust)"
Cohesion: 0.12
Nodes (5): applies_ascii_and_binary_metadata(), apply_metadata(), connect(), CONNECT_TIMEOUT, resolve_target()

### Community 32 - "Windows Installer Workflow"
Cohesion: 0.10
Nodes (20): runs-on, steps, jobs, build, name, on, push, workflow_dispatch (+12 more)

### Community 33 - "Tauri Config"
Cohesion: 0.10
Nodes (20): app, security, windows, build, beforeBuildCommand, beforeDevCommand, devUrl, frontendDist (+12 more)

### Community 34 - "Nav Rail & Toaster"
Cohesion: 0.24
Nodes (17): Ario(), ArioProps, dot(), Eyes(), mouths, Toaster(), TestsSection(), cn() (+9 more)

### Community 35 - "Script Sandbox"
Cohesion: 0.17
Nodes (14): expect(), ResponseLike, RunContext, AsyncFunction, errorMessage(), formatLog(), responseApi(), runScript() (+6 more)

### Community 36 - "Collection Importers"
Cohesion: 0.22
Nodes (19): applyV2Auth(), authParams(), convertV2Items(), convertV2Request(), description(), importJson(), importNative(), importV2Collection() (+11 more)

### Community 37 - "TypeScript Config"
Cohesion: 0.10
Nodes (19): compilerOptions, allowImportingTsExtensions, isolatedModules, jsx, lib, module, moduleResolution, noEmit (+11 more)

### Community 38 - "gRPC Codec (Rust)"
Cohesion: 0.18
Nodes (3): DynamicCodec, DynamicDecoder, DynamicEncoder

### Community 39 - "Expect Assertions"
Cohesion: 0.19
Nodes (3): AssertionError, isResponseLike(), show()

### Community 40 - "Backend Test Helpers"
Cohesion: 0.18
Nodes (6): openAndCheckVersion(), TestOpenAppliesMigrationsOnce(), CORS(), sendPreflight(), TestCORSAllowsKnownOrigin(), TestCORSRejectsUnknownOrigin()

### Community 41 - "npm Scripts"
Cohesion: 0.11
Nodes (18): scripts, app:build, app:dev, build, dev, dev:app, dev:demo, dev:site (+10 more)

### Community 42 - "Key-Value Editor"
Cohesion: 0.30
Nodes (14): fromBulk(), KeyValueEditor(), KeyValueEditorProps, toBulk(), cloneItem(), cloneRequest(), newAssertion(), newExtraction() (+6 more)

### Community 43 - "App Icons"
Cohesion: 0.12
Nodes (16): App Icon 128x128@2x (256px), App Icon 128x128, App Icon 32x32, ArioQuest App Icon (icon.png, 512px master), Smiling Robot Mascot (blue line-art robot head with antenna on dark rounded square), Tauri Desktop App Icon Set, Windows Tile Logo 107x107, Windows Tile Logo 142x142 (+8 more)

### Community 44 - "gRPC Reflection"
Cohesion: 0.19
Nodes (3): describe_status(), load_pool(), reflection_impl!

### Community 46 - "HTTP Method Badges"
Cohesion: 0.26
Nodes (9): SplitPane(), SplitPaneProps, RequestPane(), isRtl(), allDone(), REQUESTS, RowState, Runner() (+1 more)

### Community 47 - "Website App Sections"
Cohesion: 0.30
Nodes (9): App(), FinalCta, Footer, Import, Keyboard, Moods, Protocols, Runner (+1 more)

### Community 48 - "ESLint Config"
Cohesion: 0.18
Nodes (10): @eslint/js@^10.0.1, eslint-plugin-react-hooks@^7.1.1, eslint-plugin-react-refresh@^0.5.7, globals@^17.12.0, typescript-eslint@^8.70.1, @eslint/js, eslint-plugin-react-hooks, eslint-plugin-react-refresh (+2 more)

### Community 49 - "Body Editor"
Cohesion: 0.27
Nodes (10): BodyMode, FormField, HttpBodyConfig, beautifyJson(), BodyEditor(), BodyEditorProps, chooseFile(), editorLanguage (+2 more)

### Community 50 - "Node TS Config"
Cohesion: 0.18
Nodes (10): compilerOptions, allowSyntheticDefaultImports, module, moduleResolution, noEmit, skipLibCheck, strict, target (+2 more)

### Community 52 - "Tauri Storage Command"
Cohesion: 0.36
Nodes (3): store_path(), store_read(), store_write()

### Community 53 - "Build Tooling Deps"
Cohesion: 0.31
Nodes (5): vite@^8.0.16, @tailwindcss/vite, vite, @vitejs/plugin-react, servers

### Community 54 - "Tauri App Info"
Cohesion: 0.32
Nodes (3): AppInfo, get_app_info(), KeyValue

### Community 55 - "React Entry Point"
Cohesion: 0.29
Nodes (5): react-dom@^19.1.0, @fontsource-variable/vazirmatn@^5.3.0, @fontsource-variable/vazirmatn, react-dom, rootElement

### Community 56 - "Prettier Config"
Cohesion: 0.29
Nodes (6): plugins, printWidth, semi, singleQuote, tailwindStylesheet, trailingComma

### Community 58 - "Website TS Config"
Cohesion: 0.33
Nodes (5): ../tsconfig.json, compilerOptions, paths, extends, include

### Community 59 - "Tauri Capabilities"
Cohesion: 0.33
Nodes (5): description, identifier, permissions, $schema, windows

## Knowledge Gaps
- **34 isolated node(s):** `Protos`, `Reflection`, `Binary`, `Multipart`, `Text` (+29 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 446 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **16 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `react` connect `Demo Banner & Icons` to `App Shell & UI Components`, `Code Editor Themes`, `Nav Rail & Toaster`, `Ario Mascot Moods`, `Editor Dependencies`, `Key-Value Editor`, `Login Card & Auth Client`, `HTTP Method Badges`, `Website App Sections`, `Method Badges & Demo Fragments`, `cURL Parser`, `Website Actions & i18n`, `React Entry Point`, `Core Request Types`, `Website Motion & Hero`?**
  _High betweenness centrality (0.040) - this node is a cross-community bridge._
- **What connects `Protos`, `Reflection`, `Binary` to the rest of the system?**
  _34 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `App Shell & UI Components` be split into smaller, more focused modules?**
  _Cohesion score 0.050822417019600115 - nodes in this community are weakly interconnected._
- **Why does `react-i18next` connect `Demo Banner & Icons` to `App Shell & UI Components`, `Code Editor Themes`, `Nav Rail & Toaster`, `Ario Mascot Moods`, `Editor Dependencies`, `Key-Value Editor`, `Login Card & Auth Client`, `HTTP Method Badges`, `i18n Setup`, `Method Badges & Demo Fragments`, `Body Editor`, `cURL Parser`, `Assertion Engine`, `Website Actions & i18n`, `Core Request Types`, `Website Motion & Hero`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **Should `Code Editor Themes` be split into smaller, more focused modules?**
  _Cohesion score 0.0558641975308642 - nodes in this community are weakly interconnected._
- **Why does `Expectation` connect `Expect Chain Words` to `Script Sandbox`, `Expect Assertions`, `Expect Deep Equality`, `Expect Type Checks`, `Expect Comparisons`?**
  _High betweenness centrality (0.036) - this node is a cross-community bridge._
- **Should `Backend Server & Auth Model` be split into smaller, more focused modules?**
  _Cohesion score 0.0726950354609929 - nodes in this community are weakly interconnected._