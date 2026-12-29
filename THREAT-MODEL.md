# Threat model

pipe-fittings is a Go library that Flowpipe, Powerpipe, Steampipe and Tailpipe build on. It has no binary and
no server of its own: its code runs inside one of those apps, with the rights of the user who started it.

This file names what an attacker would want, who can reach the code from outside, and each trust boundary with
the control that holds it. The security audit re-checks it. Update it in the same pull request as a change that
adds a boundary or moves a control.

`<APP>` below is the app's name in capitals, as in `POWERPIPE_PERMITTED_ROOT_PATHS`.

## Assets

| Asset | Where it is |
|---|---|
| The user's files | Anything the user's account can read or write |
| Credentials | Connection and credential blocks in config files, environment variables, the saved Pipes token, `<APP>_GIT_TOKEN`, the Docker credential store, database passwords in connection strings |
| Installed plugins and mods | The plugins folder and `versions.json` in the install folder; the mods folder, `mod.pp` and `.mod.cache.json` in the workspace. A plugin is a program the app runs, so replacing one is running code as the user |
| Database contents | The Postgres, MySQL, DuckDB, SQLite, Steampipe and Tailpipe databases a mod queries, and the snapshots made from the results |

## Who reaches the code from outside

| Who | What they control |
|---|---|
| An OCI registry, or whoever publishes to it | A plugin image: its manifest, config, layers and the file names in them |
| The author of a mod, or of a mod it depends on | HCL, SQL, `require` blocks, symlinks and any config file in the mod's folder |
| A git host | The tags, branches and commits a mod is cloned from |
| Whoever last edited the workspace | `.mod.cache.json` and local `path` dependencies |
| Turbot Pipes | API replies: workspace details, a database password, connection credentials |
| A database server | Query results and error text |
| DuckDB's extension repository | The `inet` extension, which is installed when a DuckDB database is opened |
| Turbot's version check service | The version details shown to the user |

The user who runs the app, their command line and their environment are trusted. So is another program already
running as that user.

## The permitted folders setting

Several controls below apply only when `<APP>_PERMITTED_ROOT_PATHS` is set. It is a comma-separated list of
absolute folders, read from the environment only, by `permitted_paths.Load`. **When it is unset, a mod is
trusted with every file the user can reach**, through HCL functions and through SQL. Setting it adds the controls
marked "with the setting on" in boundary 2, and all of those in boundary 3. It is not a sandbox, and it does not
make a mod you do not trust safe to run.

- `permitted_paths.Check` follows every symlink in a path and refuses one that ends outside the folders. The
  caller opens the path it returns, not the one it was given.
- A setting that cannot be read, such as one with a relative entry, fails every check rather than none.

Tests: `permitted_paths/permitted_paths_test.go`.

It limits only the file access those boundaries list. It does not limit the network or the environment: a mod can
still name any database host, and the HCL `env` function still reads any environment variable, tokens included. A
file that an app reads in its own code is the app's to check.

## Trust boundaries

### 1. Plugin images from any OCI registry

A user can install a plugin from any registry, so every part of the image is untrusted until it is checked.

| Threat | Control | Where |
|---|---|---|
| The content is not what the manifest or the pin names | oras-go checks each blob against its digest. For a plugin pinned by digest, `Pull` also refuses a manifest with another digest. `ImageRef.Validate` refuses a malformed digest, and a ref with both a version and a digest | `ociinstaller/oci_downloader.go`, `ociinstaller/imageref.go` |
| A layer's title or its archive writes outside the temp folder | The oras-go file store refuses paths and links that leave its folder. Its `AllowPathTraversalOnWrite` option stays off | `ociinstaller/oci_downloader.go` |
| The binary's gzip header names a file outside the plugin folder | `gzipDestFile` takes only a plain file name and resolves it with `filepaths.ResolveInside`. The file is created with mode 0755 | `ociinstaller/zip.go` |
| The binary unpacks to a huge size | `Ungzip` stops at 500 MB | `ociinstaller/zip.go` |
| The image replaces the user's config | A config file is copied only when none of that name exists | `ociinstaller/plugin.go` |
| Registry credentials reach another registry | They are looked up by the registry's own host. If they are rejected, one retry is made without any | `ociinstaller/oci_downloader.go` |

Tests: `ociinstaller/zip_test.go`, `ociinstaller/zip_unix_test.go`, `TestInstallPluginByDigest` and
`TestDigestRefIsRefused` in `ociinstaller`.

Not covered: a digest shows that content is unchanged, not that it is safe. There is no signature check, and a tag can
be moved. Installing a plugin is trusting its publisher to run code. Pin a digest to stay on content you have
reviewed.

### 2. Mods from git and local paths

A mod's name, version, branch and tag become a folder path, and its repo can hold symlinks.

| Threat | Control | Where |
|---|---|---|
| A `require` block or lock file entry names a folder outside the mods folder | `filepaths.ResolveInside` refuses empty and absolute paths and any `..`. It runs before anything is cloned, and on every lock file entry when the file is loaded | `modinstaller/mod_installer.go` (`validateRequirement`), `versionmap/workspace_lock.go` (`validateInstallCache`) |
| An install writes through a symlink that a cloned repo holds | `filepaths.ResolveInsideNoSymlinks` refuses a destination that goes through one | `modinstaller/mod_installer.go` (`getInstallPath`) |
| A symlink in a mod leads a later read outside | With the setting on, `permitted_paths.CheckSymlinks` refuses the workspace or mod at install and at load, and a refused clone is deleted. `--force` does not skip it | `modinstaller/mod_installer.go`, `load_mod/load_mod.go`, `workspace/load_workspace.go` |
| A local `path` dependency reads another folder | With the setting on, the folder must lie inside the permitted ones | `modinstaller/mod_installer.go` (`checkLocalMod`), `versionmap/workspace_lock.go` |
| Two commands at once lose or mix each other's changes | An exclusive lock on the mod location (Linux and macOS), and files replaced in one step | `modinstaller/mod_lock.go`, `utils/write_file_atomic.go` |

Tests: `filepaths/contained_path_test.go`, `TestPermittedModInstallRoutes`,
`TestInstallRefusesRequireOutsideModsFolder` and `TestConcurrentInstallsKeepBothMods` in `modinstaller`,
`TestLoadWorkspaceLockRefusesEntriesOutsideModsFolder` in `versionmap`, `TestPermittedModLoadRoutes` in `load_mod`,
`TestLoadRefusesWorkspaceSymlinkOutside` in `workspace`.

Not covered: mods are not signed. The lock file records a commit to find updates, and an install does not check a
clone against it. A person's own symlink in the mods folder still loads, unless the setting is on and it leads
outside the permitted folders. `<APP>_GIT_TOKEN` signs in to
the git hosts that mods come from, so use a token that can only read mods.

### 3. Mod and config content that names files and databases

A mod can ship its own config files, so a value from one is treated as mod content. Every control here needs the
setting on.

| Threat | Control | Where |
|---|---|---|
| An HCL file function reads outside the folders | `file`, `fileexists`, `filebase64` and the file hash functions open only a checked path. `fileset` refuses a pattern that climbs out, and leaves out matches that resolve outside | `funcs/permitted_paths.go` |
| A connection string opens a file or loosens a driver | `backend.ConfineModConnectionString` checks DuckDB and SQLite files and Postgres certificate and password files. It refuses options on DuckDB and SQLite values, `duckdbinit://`, Postgres service files and MySQL `allowAllFiles` | `backend/permitted_paths.go`, called from `connection`, `parse/decode.go`, `modconfig/mod_version_constraint.go` and `workspace_profile/workspace_profile_powerpipe.go` |
| SQL in DuckDB reads or writes other files | Each connection turns off external access, extension loading and stored secrets, allows only the permitted folders, locks the configuration, then reads it back. A symlink in the folders that leads out stops the open | `backend/duckdb_permitted.go` |
| SQL in SQLite attaches another file | An authorizer refuses `ATTACH` and `VACUUM INTO` outside the folders, and any file name it cannot judge | `backend/sqlite_permitted.go` |
| `tailpipe connect` runs an init script the lock cannot hold | Tailpipe connections are refused | `connection/tailpipe.go` |
| A Powerpipe workspace profile points at another folder | `mod_location` and a local `snapshot_location` are checked | `workspace_profile/workspace_profile_powerpipe.go` |

Tests: `funcs/permitted_paths_test.go`, `TestConfineModConnectionString`, `TestPermittedDatabaseRoutes`,
`TestDuckDBPermittedLockdown` and `TestSqlitePermittedAttach` in `backend`, `TestConnectionPermitted` in
`connection`, `TestLoadPowerpipeWorkspaceProfilesPermitted` in `parse`.

Not covered: on Postgres, MySQL and Steampipe, SQL runs with all the rights of the database user in the connection
string. Give a mod a read-only user. DuckDB checks the signature of the `inet` extension itself, and this library
leaves that check on.

### 4. Pipes tokens and workspace calls

| Threat | Control | Where |
|---|---|---|
| Another account on the machine reads the saved token | `SaveToken` creates the file with mode 0600 | `pipes/login.go` |
| A token is read in transit | Calls use HTTPS. The one exception is a connection's `cloud_host` set to the local test host, `localhost:7104` | `pipes/api.go`, `connection/pipes_connection_metadata.go` |
| A connection's `cloud_host` is mistyped | `validate` compares its ending with a list of Pipes hosts | `connection/pipes_connection_metadata.go` |
| A snapshot shares more than intended | It is visible to its workspace only, unless the user asks to share it with anyone who has the link. SQL, source definitions and search paths are removed from its panels first | `pipes/snapshot.go`, `steampipeconfig/snapshot.go` |

Tests: `TestPipesConnectionMetadata_validate` and `TestPipesConnectionMetadata_endpoint` in `connection`,
`TestWriteStrippedJson_StripsProperties` in `steampipeconfig`. The `pipes` package has no tests.

Not covered: nothing here keeps a Pipes token from a mod, as a mod can read the environment. Do not run a mod you do
not trust where a token is set. A snapshot also holds the query results, inputs, variables and its top-level search
path, so whoever can open it can read them.

### 5. Credential files and output

| Threat | Control | Where |
|---|---|---|
| A credential is printed | `sanitize.Instance` redacts known field names and known token formats. The JSON printer uses it by default | `sanitize/sanitizer.go`, `secrets`, `printers/json_printer.go` |
| A credential reaches the log | A refused connection is logged by name and type only, and an unreadable connection string by type only | `parse/decode.go`, `steampipeconfig/pipes_workspace.go` |
| An error quotes a connection string or a sensitive path | A refusal under the setting names the option or the path, never the whole string, and hides a path marked sensitive | `backend/permitted_paths.go`, `funcs/permitted_paths.go` |

Tests: `sanitize/sanitizer_test.go`, `secrets/secrets_auth_test.go`,
`TestResolveConnectionStringRefusedConnectionLogsNoCredentials` in `parse`,
`TestIsPipesWorkspaceConnectionStringDoesNotLogConnectionString` in `steampipeconfig`,
`TestPermittedPaths_On_SensitivePathIsRedacted` in `funcs`.

Not covered: redaction matches names and patterns, so it is a safety net, not a boundary. The table, YAML and
string printers redact nothing unless the app sets their `Sanitizer`. Config files that hold credentials
keep whatever permissions the user gave them.

## Out of scope

- The apps' own servers, command lines and file reads. Each app owns those.
- An attacker who already runs programs as the user, including one who changes files inside the permitted folders
  while a check runs.
- Plugins once they run. A plugin is a program with the user's rights.
