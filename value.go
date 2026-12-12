package env

import (
	"os"
	"strconv"
	"time"
)

// scalar limits inference to the exact types supported by the scalar parser.
type scalar interface {
	string | bool | int | int64 | uint | uint64 | float64 | time.Duration
}

// Get reads key using the type of fallback. Missing, empty, or invalid values use
// fallback. Explicit zero and false values take precedence over the default.
// Supported defaults are string, bool, int, int64, uint, uint64, float64, and time.Duration.
// @group Typed getters
// @behavior readonly
//
// Example: typed defaults
//
//	_ = os.Setenv("WORKERS", "0")
//	fmt.Println(env.Get("WORKERS", 4))
//	// 0
//	_ = os.Unsetenv("HTTP_TIMEOUT")
//	fmt.Println(env.Get("HTTP_TIMEOUT", 5*time.Second))
//	// 5s
//	_ = os.Setenv("MAIL_ENABLED", "off")
//	mail := env.WithPrefix("MAIL")
//	fmt.Println(env.Get(mail.Key("ENABLED"), true))
//	// false
func Get[T scalar](key string, fallback T) T {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := parseScalar[T](raw)
	if err != nil {
		return fallback
	}
	return value
}

// MustGet reads a required setting at startup. Missing, empty, or invalid
// values panic with the key so diagnostics never expose the raw value.
// It accepts the same scalar types as Get.
// @group Typed getters
// @behavior panic
//
// Example: required settings
//
//	_ = os.Setenv("PORT", "8080")
//	fmt.Println(env.MustGet[int]("PORT"))
//	// 8080
//	_ = os.Setenv("HTTP_TIMEOUT", "2s")
//	fmt.Println(env.MustGet[time.Duration]("HTTP_TIMEOUT"))
//	// 2s
func MustGet[T scalar](key string) T {
	raw := os.Getenv(key)
	if raw == "" {
		panic("env variable missing: " + key)
	}
	value, err := parseScalar[T](raw)
	if err != nil {
		panic("invalid env variable: " + key)
	}
	return value
}

// parseScalar keeps optional and required settings on the same parsing rules.
func parseScalar[T scalar](raw string) (T, error) {
	var zero T
	var value any
	var err error
	switch any(zero).(type) {
	case string:
		value = raw
	case bool:
		value, err = parseBool(raw)
	case int:
		value, err = strconv.Atoi(raw)
	case int64:
		value, err = strconv.ParseInt(raw, 10, 64)
	case uint:
		var n uint64
		n, err = strconv.ParseUint(raw, 10, strconv.IntSize)
		value = uint(n)
	case uint64:
		value, err = strconv.ParseUint(raw, 10, 64)
	case float64:
		value, err = strconv.ParseFloat(raw, 64)
	case time.Duration:
		value, err = time.ParseDuration(raw)
	}
	if err != nil {
		return zero, err
	}
	return value.(T), nil
}
