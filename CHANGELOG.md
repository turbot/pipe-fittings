# pipes-fittings

Shared Pipes Component

## [2.12.2] - 2026-12-29

### Security

- A plugin image's binary can no longer be unpacked outside the plugin folder, and is now created 0755. (#890)

## [2.12.1] - 2026-12-15

### Security

- Move the indirect dependency klauspost/compress to v1.20.2, which fixes GHSA-fpmh-frq8-7rj8. (#882)

## [2.12.0] - 2026-12-04

- A plugin can now be installed by OCI digest, and the update check leaves a pinned plugin alone. (#863)

## [2.11.1] - 2026-12-03

### Security

- When a connection string can't be read, the log names only its type, so a password in it stays out of the log. (#855)
- A refused database connection is now logged by its name and type, so its credentials no longer reach the log. (#857)

### Bug fixes

- A `mod install` or `mod update` that changes nothing leaves `.mod.cache.json` untouched, so a running `powerpipe server` does not reload. (#843)
- Two `mod install` or `mod uninstall` commands run at once on the same mod location now keep every mod: the second waits for the first and says so. `mod.pp` and `.mod.cache.json` are replaced in one step, so an interrupted write leaves the old file whole. (#844)

## v2.10.0 [2026-11-24]

* Add `<APP>_PERMITTED_ROOT_PATHS`, for example `POWERPIPE_PERMITTED_ROOT_PATHS`: a comma-separated list of absolute folders, in the same format as Steampipe's `STEAMPIPE_SDK_PERMITTED_ROOT_PATHS`. When it is set, pipe-fittings keeps these inside the folders: the HCL file functions; the DuckDB and SQLite files, Postgres file options and MySQL `allowAllFiles` in a database value, `.ppc` connection or workspace profile, and a profile's `mod_location` and `snapshot_location`; mod SQL in DuckDB (locked `allowed_directories`, with external access and extension loading off) and SQLite (`ATTACH`); symlinks in mod repos; and `require` and lock-file paths. `duckdbinit://` values, options on DuckDB and SQLite values, and Postgres service files are refused from mods, and so are Tailpipe connections. A relative entry stops the app at start. An app's own file reads must check the setting themselves. When it is unset, nothing changes. ([#837](https://github.com/turbot/pipe-fittings/pull/837), [#840](https://github.com/turbot/pipe-fittings/pull/840), [#841](https://github.com/turbot/pipe-fittings/pull/841))
* Fix `mod install` so that every dependency stays inside the mods folder. Install now also refuses to write through a symlink, including one that a person has linked into the mods folder; a linked mod still loads. ([#836](https://github.com/turbot/pipe-fittings/pull/836))
* Move to tablewriter v1.1.5. An app that calls tablewriter itself must move to its v1 API, and an app that uses the Steampipe plugin SDK needs SDK v6.2.2 or later. Table output matches v0's, apart from the edge cases listed in [#838](https://github.com/turbot/pipe-fittings/pull/838). ([#838](https://github.com/turbot/pipe-fittings/pull/838))
* The module now needs Go 1.26. Update dependencies, including go-git 5.19.2, pgx 5.9.2, grpc 1.83.2, golang.org/x/crypto 0.55.0 and golang.org/x/net 0.58.0. Apps that use pipe-fittings now get at least go-duckdb 2.4.3, go-sqlite3 1.14.52 and go-yaml 1.17.1. ([#821](https://github.com/turbot/pipe-fittings/pull/821), [#824](https://github.com/turbot/pipe-fittings/pull/824), [#840](https://github.com/turbot/pipe-fittings/pull/840))

## v2.9.5 [2026-11-11]

* Cut memory use when exporting a snapshot. The snapshot is now converted and written one panel at a time, and a panel's rows one row at a time, instead of holding several full copies of it in memory. The exported file is byte for byte the same as before. ([#816](https://github.com/turbot/pipe-fittings/pull/816))
* Load only the resources that a run needs. A caller can now set resource targets so that the parser decodes only the targets and the resources they reference, in the mod and its dependency mods; with no targets set, every resource is decoded as before. Source definitions of resources and references now share one copy of each file's text instead of copying it, which cuts the memory held after a load. ([#817](https://github.com/turbot/pipe-fittings/pull/817))

## v2.9.4 [2026-09-28]

* Fix the export status message doubling the path when `--export` is given an absolute path. The "File exported to" message now prints absolute paths as-is and joins relative paths with the working directory; the exported file itself was always written to the right place. ([#812](https://github.com/turbot/pipe-fittings/pull/812))

## v2.9.3 [2026-07-10]

* Remove the unused `containerd` dependency from `ociinstaller`. A dead `remotes.Resolver` field (a leftover from the pre-`oras-go/v2` implementation, initialised but never invoked) was the only thing pulling in the EOL `github.com/containerd/containerd` v1 line, which trips three unfixable govulncheck advisories — GO-2026-5622, GO-2026-5338, GO-2026-5064 — in every downstream consumer. Removing it drops containerd from the module graph with no behaviour change. ([#804](https://github.com/turbot/pipe-fittings/pull/804))

## v2.9.2 [2026-06-23]

* Fix mod install failing with `permission denied` on a re-install or upgrade. go-git (>= v5.17) writes git pack files read-only, which the shared mod installer's shadow-directory commit could not overwrite. ([#801](https://github.com/turbot/pipe-fittings/pull/801))

## v2.9.1 [2026-04-21]

* Fix OCI plugin installs silently failing when stored Docker credentials for the registry are stale or revoked. The downloader now retries once anonymously on 401/403 when the credential store had an entry for the host, and warns the user to clear the stale entry with `docker logout <host>`. Closes #793.

## v2.9.0 [2026-03-24]

* Replace standalone `pgconn` with `pgx/v5/pgconn` to fix CVE-2026-4427 (pgproto3/v2 DoS). Closes #784.
* Update `google.golang.org/grpc` to v1.79.3 to fix CVE-2026-33186 (critical). Closes #784.
* Update `go.opentelemetry.io/otel/sdk` to v1.40.0 to fix CVE-2026-24051. Closes #784.
* Update `github.com/cloudflare/circl` to v1.6.3 to fix CVE-2026-1229. Closes #784.

## v2.8.0 [2026-02-13]

* Improved mod loading performance with parallel file I/O, parallel HCL parsing, and lazy loading for source definitions.

## v2.7.3 [2026-02-13]

* Fix DATE and TIMESTAMPTZ display formatting.

## v2.7.2 [2025-10-30]

* Reverted behaviour to - only show truncated row count message for table output if the row count exceeds 10,000.

## v2.7.1 [2025-10-30]

* Improved truncated row count message for table output. ([#768](https://github.com/turbot/pipe-fittings/issues/768))

## v2.7.0 [2025-09-19]

- Add DuckLake backend support for Tailpipe integration. ([#760](https://github.com/turbot/pipe-fittings/issues/760))
  - Add DuckDbInitBackend which supports using an initialization script to create a db connection.  
  - Update TailpipeConnectResponse to remove DataPath and add InitScriptPath.
  - Add TailpipeConnection handling for cached connection files being missing (as a result of cleanup).
  - Backend constructors now return errors for better error handling.
  - Optimize DuckLake performance with WAL journal mode and NORMAL synchronous mode.
  - Move DatabaseFilters to backend layer for better separation of concerns.
  - Add TailpipeWorkspaceProfile.GetDucklakeDbPath for database path resolution.
  - Add DbClient.Close calls Backend.Close if it supports it.

- Rename SafeIdentifier to SanitizeDuckDBIdentifier and make more thorough.
- Add new exit codes for connection, operation and output rendering failures.
- Add new install message for plugins not distributed via hub.tailpipe.io.
- Create a temporary parent directory for temp files in NewTempDir function and update cleanup logic.
- Add utility functions and method for DuckLake migration.
- Update `CopyDir` and `MoveDirContents` function signatures to accept a ctx.
- Add ExitCodeMigrationUnsupported 

## 2.6.3 [2025-08-19]

* Reverted accidental removal of functions in ociinstaller package.

## 2.6.2 [2025-08-19]

* Fixed issue where a version.json file to the working directory if the plugin binary does not exist. ([#751](https://github.com/turbot/pipe-fittings/issues/751))
* Add support to use functions in Steampipe connection configs. ([#750](https://github.com/turbot/pipe-fittings/issues/750))
* Upgraded `hashicorp/go-getter` to remediate high vulnerabilities.

## 2.6.1 [2025-08-01]

* Update ResourceFilter to support parsing of JSON path expressions through the `--where` arg. ([#735](https://github.com/turbot/pipe-fittings/issues/735))

## 2.6.0 [2025-07-24]

* Compiled with Go 1.24.
* Fixed `ParseTime` func returning non-UTC times for relative times.
* Upgraded `cloudflare/circl` and `oauth2` to remediate high vulnerabilities.

## 2.5.2 [2025-06-26]

* Add `constants.ArgOverwrite`

## 2.5.1 [2025-06-02]

* Add `constants.ArgReindex`

## 2.5.0 [2025-06-02]

* Add DecodePlugin function to share functionality between steampipe and export. ([#722](https://github.com/turbot/pipe-fittings/issues/722))

## 2.4.2 [2025-05-20]

* Fix issue where the `from` property in Tailpipe connections was getting parsed incorrectly. ([#717](https://github.com/turbot/pipe-fittings/issues/717))

## 2.4.1 [2025-05-14]

* Add `remain` to HclTag struct.

## 2.4.0 [2025-05-14]

* Add `plugin_memory_max_mb`, `memory_max_mb`, `temp_dir_max_mb` options to TailpipeWorkspaceProfile. Also add `TEMP_DIR_MAX_MB` env var and `temp-dir-max-mb` argument. ([#707](https://github.com/turbot/pipe-fittings/issues/707))

## v2.3.6 [2025-05-06]

* Fix issue where system-ingestible outputs were humanised(comma separated) leading to a breaking change in Steampipe. ([#709](https://github.com/turbot/pipe-fittings/issues/709))

## v2.3.5 [2025-04-29]

* Fix plugin install/update messages to use app_specific app names. ([#701](https://github.com/turbot/pipe-fittings/issues/701))

## v2.3.4 [2025-04-25]

* Fix issue in steampipe where query batch mode outputs(json, csv, line) were not returning the rows received when any of the other rows returned an error. This has been fixed and now steampipe outputs the correct rows to stdout even when an API error occurs. ([#696](https://github.com/turbot/pipe-fittings/issues/696))
* Fix issue in steampipe query batch mode where the table output always returned a 0 row count when timing was enabled. ([#697](https://github.com/turbot/pipe-fittings/issues/697))

## v2.3.3 [2025-04-16]

* Fix comma separation - do not apply to varchar columns.

## v2.3.2 [2025-04-15]

* Fix multiple backtick escaping.
* Add comma separators to numeric output in query results.  ([#685](https://github.com/turbot/pipe-fittings/issues/685))
* Add support to `querydisplay.ColumnValueAsString` for UUID/Decimal in format received from DuckDB.

## v2.3.1 [2025-04-03]

* Update auto_escape deprecation warning

## v2.3.0 [2025-04-02]
* Add CSV and JSON exporters for powerpipe query run export. ([#651](https://github.com/turbot/pipe-fittings/issues/651))
* Added metadata to InstalledVersion file. ([#657](https://github.com/turbot/pipe-fittings/issues/657))
* `ParseHclFiles` no longer accepts parse opts and does not do any file data escaping. Instead `ApplyPropertyEscaping` added to escape source data.
* Fix `InvalidRelativeTimeFormat` error message.
* Add GetSubType to ResourceNameParser.
* Add String function for `hclhelpers.Range`.
* Export DecodeHclBodyIntoStruct.

## v2.2.0 [2025-02-21]
* Add `GetQueriesFromArgs` func to resolve queries from args. ([#652](https://github.com/turbot/pipe-fittings/issues/652))

## v2.1.1 [2025-02-11]
* Get credentials from the platform-default native credentials store for turbot-hosted private plugins. ([#643](https://github.com/turbot/pipe-fittings/issues/643))

## v2.1.0 [2025-02-11]
* TailpipeConnection now supports indexes/partitions in addition to to/from. ([#632](https://github.com/turbot/pipe-fittings/issues/632)).
* Move `secrets` package from steampipe-plugin-code.

## v2.0.1 [2025-02-02]

* Add backend.NameFromConnectionString. ([#631](https://github.com/turbot/pipe-fittings/issues/631)).
* Show row count only when paged in querydisplay table
* Add constants.ArgQuiet

## v2.0.0 [2025-01-30]

* Add support for `tailpipe` and tailpipe detections within `powerpipe`
* Remove flowpipe and powerpipe specific resources and move into their respective app repos. ([#603](https://github.com/turbot/pipe-fittings/issues/603)).
* ConnectionStringFromConnectionName returns ConnectionStringProvider
* DuckDBBackend installs and loads duckdb extensions from pipes extensions dir
* Add TailpipeConnection, which invokes `tailpipe connect`, passing time range
* Add TailpipeWorkspaceProfile
* Add support for decoding Detection and DetectionBenchmark
* Add reflect.InstanceOf to instantiate a an instance of a generic type
* Add IsValidDir() to determine if a given path is an existing directory
* Add SafeBoolEqual func
* Add tailpipe hub API endpoint
* Add hclhelpers.BlockRangeWithLabels
* Add Add EnsurePipesDuckDbExtensionsDir
* Add SqlFilter
* Add ParseTime
* Add UserConfirmationWithDefault
* Limit table query output to 10000 rows


## v1.7.3 [2024-01-07]

_What's new_

* Added support for installing mods from GitLab repositories.

## v1.7.2 [2024-12-23]

_What's new_

* Updated `golang.org/x/crypto` to v0.31.0.

## v1.7.1 [2024-12-23]

_What's new_

* Added `ResetCache` function to reset the all in-memory cache.

## v1.7.0 [2024-12-20]

_What's new_

* Improved performance of mod loading when there's a lot of `connections`.
* Added in memory cache functionality.

## v1.6.6 [2024-11-21]

_Bug fixes_

* Update uploaded pipes snapshot URL to include `/powerpipe`.

## v1.6.5 [2024-10-25]

_Bug fixes_

* Typos in error messages.
* Crashes in Go to HCL conversion for complex types.

## v1.6.4 [2024-10-24]

_Bug fixes_

* Coerce input variable entered from terminal to the correct type. ([#595](https://github.com/turbot/pipe-fittings/issues/595)).

## v1.6.3 [2024-10-23]

_Bug fixes_

* `form_url` should be sanitized.

## v1.6.2 [2024-10-22]

_Bug fixes_

* Removed buggy database connection string redaction that may cause some JSON string to be invalid. ([#594](https://github.com/turbot/pipe-fittings/issues/594)).

## v1.6.1 [2024-10-22]

_What's new_

 * Support setting a variable of type Connection using a connection string or cloud workspace handle. ([#592](https://github.com/turbot/pipe-fittings/issues/592)).


## v1.6.0 [2024-10-22]

_What's new_

* `Pipeling Connection` resource to replace `Credential`. ([#449](https://github.com/turbot/pipe-fittings/issues/449)).
* Custom type (`connection` and `notifier` ) for pipeline param and mod variable. ([#523](https://github.com/turbot/pipe-fittings/issues/523)).

_Bug fixes_

* Fix missing fields when importing Jira connections. ([#577](https://github.com/turbot/pipe-fittings/issues/577))

## v1.5.7 [2024-09-23]

_Bug fixes_

* Flowpipe pipeline will no longer crash if user provided a non-map type reference (another case).

## v1.5.6 [2024-09-23]

_Bug fixes_

* Flowpipe pipeline will no longer crash if user provided a non-map type reference.

## v1.5.5 [2024-09-03]

_What's new_

* `tags` arguments to Flowpipe pipeline param and mod variable.

## v1.5.4 [2024-08-22]

_What's new_

* JSON extension support for `duckdb` backends. ([#442](https://github.com/turbot/pipe-fittings/issues/442))

## v1.5.3 [2024-08-22]

* Flowpipe triggers now appears as top level resources, allowing them to be listed from the root mod. ([#444](https://github.com/turbot/pipe-fittings/issues/444))

## v1.5.2 [2024-08-14]

* Flowpipe pipeline param default value compatibility test with the declared type may fail for complex types. ([#441](https://github.com/turbot/pipe-fittings/issues/441)) 

## v1.5.1 [2024-08-13]

_Bug fixes_

* CLI notification messages should be printed to stderr to avoid interfering with stdout. ([#437](https://github.com/turbot/pipe-fittings/issues/437))

## v1.5.0 [2024-08-13]

_What's new_

* `type_string` attribute to `Variable` and `PipelineParam` definition. `type` in its current format is deprecated and it will be changed native `cty type` JSON serialisation in the future. ([#435](https://github.com/turbot/pipe-fittings/issues/435)).
* `param` to `Trigger` definition.
* safe pointer dereference function.
* JSONTime type to handle time.Time in JSON output.
* `GoToHCLString` function that converts a Go data structure to an HCL string.

_Bug fixes_

* `CtyTypeToHclType` function to handle complex types.
* Pipeline param default value compatibility test with the declared type. ([#436](https://github.com/turbot/pipe-fittings/issues/436)).

## v1.4.3 [2024-07-12]

* Updated github.com/hashicorp/go-getter to v1.7.5.

## v1.4.2 [2024-07-03]

_Bug fixes_

* Unique column name generator should take hash using the column index as an input rather than appending occurrence index to the hashed output. ([#426](https://github.com/turbot/pipe-fittings/issues/426)).
* Fix exception when migrating steampipe mod lock file for powerpipe. ([#429](https://github.com/turbot/pipe-fittings/issues/429))

## v1.4.1 [2024-06-10]

* Update snapshot schema version to `20240607`. ([#423](https://github.com/turbot/pipe-fittings/issues/423))

## v1.4.0 [2024-06-07]

_What's new_

* Update mod install to only install or update mods which are command targets (and their dependencies). Default pull mode for install is `latest` if there is a target, and `minimal` if no target is given. ([#415](https://github.com/turbot/pipe-fittings/issues/415))
* Add UniqueNameGenerator functions to generate random unique column names for query JSON output. ([#417](https://github.com/turbot/pipe-fittings/issues/417))
* use `github.com/turbot/pipes-sdk-go` instead of `github.com/turbot/steampipe-cloud-sdk-go`. ([#418](https://github.com/turbot/pipe-fittings/issues/418))
* Updated `pgx` and `pgconn` to latest versions.

## v1.3.4 [2024-05-31]

_Bug fixes_

* Params should be ordered as defined in the pipeline definition ([#408](https://github.com/turbot/pipe-fittings/issues/408))

## v1.3.3 [2024-05-23]

_Bug fixes_

* Fix mod `require` block being rewritten incorrectly when installing a mod if the require block exists but does not contain mod requirements. ([#406](https://github.com/turbot/pipe-fittings/issues/406))
* Fix install status display when  updating transitive dependencies. 

## v1.3.2 [2024-05-23]

_Bug fixes_

* Apps should respect the app version constraint defined in the correctly name `require` sub-block. ([#405](https://github.com/turbot/pipe-fittings/issues/405))

## v1.3.1 [2024-05-21]

_Bug fixes_

* Unresolved pipeline should be added to the "unresolved block" so it can be resolved in a subsequent parse. ([#402](https://github.com/turbot/pipe-fittings/issues/402))

## v1.3.0 [2024-05-13]


## v1.2.2 [2024-05-11]

_Bug fixes_

* File load ordering issue with map type `locals`. Manifest in issue ([#399](https://github.com/turbot/pipe-fittings/issues/399))


## v1.2.1 [2024-05-10]

_Bug fixes_

* Trigger's common attributes (title, description, tags, documentation) should allow function and expresion. ([#394](https://github.com/turbot/pipe-fittings/issues/394)).

## v1.2.0 [2024-04-23]

_What's new?_
 
- Add `benchmark_timeout` and `dashboard_timeout` to Powerpipe workspace profile ([#391](https://github.com/turbot/pipe-fittings/issues/391)).

## v1.1.2 [2024-04-22]

_Bug fixes_
 
- When calling mod update, respect the argument (if any) and only update specified mods. ([#388](https://github.com/turbot/pipe-fittings/issues/388)).
- Fix display of updates to transitive dependencies. ([#389](https://github.com/turbot/pipe-fittings/issues/389)).

## v1.1.1 [2024-04-10]

_Bug fixes_

- Update variable parsing to better handle extraneous space characters - update sanitiseVariableNames to handle multiple spaces. ([#384](https://github.com/turbot/pipe-fittings/issues/384)).

## v1.1.0 [2024-04-09]

_What's new?_

* Support installing private mods using a github app token. ([#381](https://github.com/turbot/pipe-fittings/issues/381)).
* Update mod installation to use app-specific git token env vars - POWERPIPE_GIT_TOKEN and FLOWPIPE_GIT_TOKEN. ([#382](https://github.com/turbot/pipe-fittings/issues/382)).

## v1.0.5 [2024-04-12]

_Bug fixes_

* Fixed loop equality check.
* Duplicate step names are now detected and reported as an error.
* Crash when using param in query step's args.
* Better error message for invalid notifier reference.

## v1.0.4 [2024-04-01]

_Bug fixes_

* Fixed misleading error messsage when parsing step dependencies.

## v1.0.3 [2024-03-26]

_Bug fixes_

* Enable `loop` block for `container`, `function`, `message` and `input` steps.
* Allow using HCL expression for `max_currency` attribute.
* `throw`, `error` and `retry` block now works for `input` step.

## v1.0.2 [2024-03-18]

_Bug fixes_

* Add resource metadata after loading mod definition. ([#372](https://github.com/turbot/pipe-fittings/issues/372)).

## v1.0.1 [2024-03-15]

_Bug fixes_

* Erroneous error message detecting a missing credential where there isn't one.
* HCL `try()` function should be evaluated at runtime rather than parse time.
* Add filename and line number information in step validation error messages.

## v1.0.0 [2024-03-14]

_What's new?_

* Optimize workspace load time for large workspaces, i.e. multiple dependent mods.
* Strip quotes in a string if it exists in the beginning and end of the string for string -> type coerce function used by Flowpipe to parse CLI args.
* Better error messages for Flowpipe pipeline run (just for credentials currently).

## v0.3.4 [2024-03-08]

_Bug fixes_

* Only detect logical changes in step's throw block.
* HCL expression comparison for conditional operator now works.

## v0.3.3 [2024-03-07]

_What's new?_

* Optimize workspace load time when only variables are being loaded.  ([#357](https://github.com/turbot/pipe-fittings/issues/357)). 

## v0.3.2 [2024-03-07]

_Bug fixes_

* Pipeline step input should not trigger a re-load with empty line changes in its definition. ([#297](https://github.com/turbot/pipe-fittings/issues/297)).

## v0.3.1 [2024-03-06]

_What's new?_

* Support for Powerpipe workspace profiles.

_Bug fixes_

* Better error message for variable validation errors to indicate the variable location if available. ([#356](https://github.com/turbot/pipe-fittings/issues/356)).
* Add support for loading variables from  legacy (steampipe) vars file. ([#350](https://github.com/turbot/pipe-fittings/issues/350)).
* Add missing snapshot tags for dashboard resources. ([#355](https://github.com/turbot/pipe-fittings/issues/355)).

## v0.3.0 [2024-03-05]

_What's new?_

* Credential Import, Notifier and Integration resources.

_Bug fixes_

* Triggers are missing required field validation ([#225](https://github.com/turbot/pipe-fittings/issues/255)).
* Missing pipeline output validation ([#239](https://github.com/turbot/pipe-fittings/issues/239)).
* Validate default param value against param type ([#262]((https://github.com/turbot/pipe-fittings/issues/262))
* Removed titles when merging multiple error messages ([#263]((https://github.com/turbot/pipe-fittings/issues/263))
* File watcher reliability improvements.

## v0.2.2 [2024-02-02]

_Bug fixes_

* Missing error handling during the conversion of Go struct to CTY value.
* Invalid `type` in pipeline param definition should throw a parsing error ([#252](https://github.com/turbot/pipe-fittings/issues/252)).

## v0.2.1 [2024-02-02]

_Bug fixes_

* Incorrect conversion of Go struct to CTY value.

## v0.2.0 [2024-01-24]

_What's new?_

* Added credentials support for the following plugins: 
  - BitBucket
  - Datadog
  - Freshdesk
  - JumpCloud
  - ServiceNow 
  - Turbot Guardrails
* Added Query Trigger mod resource

_Enhancements_

* Container step now supports `Source` in addition to `Image`.
* Added `enabled` attribute to Flowpipe Triggers.
* Added `method` block to HTTP Trigger
* New intervals (`5m`, `10m`, `15m`, `30m`, `60m`, `1h`, `2h`, `4h`, `6h`, `12h`, `24h`) are now supported for the Schedule and Query Triggers.

_Bug fixes_

* Fixed an issue in the bootstrap process for identifying the config path.

## v0.1.0 [2023-12-13]

Shared components for use across pipe projects.