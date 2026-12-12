# Upgrade from Env v2 to v3

Env v3 uses two functions for scalar settings. Use `Get` with a Go default for optional settings. Use `MustGet[T]` for settings that must be valid at startup. The minimum Go version stays at 1.24.4. Existing environment files and loading precedence stay the same.

## Change the import

After v3 is published, run `go get goforj.dev/env/v3@v3.0.0`. Change imports from `goforj.dev/env/v2` to `goforj.dev/env/v3`. Go still calls the package `env`. Libraries that depend on v2 can remain on v2. Keep dotenv loading in one place because each major version tracks its own reload state.

## Convert scalar defaults

The default determines the return type. Quoting a number gives you a string. Use an explicit conversion to select a numeric width or an unsigned type. Import `time` for duration defaults.

| v2 | v3 |
| --- | --- |
| `env.Get("HOST", "localhost")` | `env.Get("HOST", "localhost")` |
| `env.Value("WORKERS", 4)` | `env.Get("WORKERS", 4)` |
| `env.GetInt("PORT", "8080")` | `env.Get("PORT", 8080)` |
| `env.GetInt64("LIMIT", "100")` | `env.Get("LIMIT", int64(100))` |
| `env.GetUint("COUNT", "4")` | `env.Get("COUNT", uint(4))` |
| `env.GetUint64("SIZE", "0")` | `env.Get("SIZE", uint64(0))` |
| `env.GetFloat("RATE", "1")` | `env.Get("RATE", 1.0)` |
| `env.GetBool("DEBUG", "off")` | `env.Get("DEBUG", false)` |
| `env.GetDuration("TIMEOUT", "5s")` | `env.Get("TIMEOUT", 5*time.Second)` |
| `mail.GetInt("PORT", "587")` | `env.Get(mail.Key("PORT"), 587)` |
| `read := env.Get` | `read := env.Get[string]` |

For a default computed from text, parse it once before calling `Get`. For example, use `time.ParseDuration` and check the error. To preserve a v2 empty or invalid fallback, pass the typed zero value such as `time.Duration(0)`.

Missing, empty, and invalid settings use the default. Explicit zero and false take precedence. The supported scalar types are exactly the eight types above. Convert custom named types at the call boundary.

Use `scope.Key` for all numeric, boolean, and duration reads. The scoped string getter and the enum, slice, and map helpers keep their v2 signatures.

## Convert required settings

| v2 | v3 |
| --- | --- |
| `env.MustGet("TOKEN")` | `env.MustGet[string]("TOKEN")` |
| `env.MustGetInt("PORT")` | `env.MustGet[int]("PORT")` |
| `env.MustGetBool("DEBUG")` | `env.MustGet[bool]("DEBUG")` |

The type argument is required because there is no default to infer it from. All eight scalar types work. Missing, empty, or invalid settings panic. Invalid values now share one diagnostic that names the key. Update tests that compare exact panic messages.

## Verify the migration

Run `go mod tidy` and `go test ./...` in every module you changed. Check optional settings with an unset variable and with explicit zero or false. Test required settings with missing and malformed values before deploying.
