package env

import (
	"os"
	"strconv"
	"time"
)

// scalar limits inference to the exact types supported by the existing environment getters.
type scalar interface {
	string | bool | int | int64 | uint | uint64 | float64 | time.Duration
}

// Value reads key using the type of fallback. Missing, empty, or invalid values use
// fallback. Explicit zero and false values take precedence over the default.
// Supported defaults are string, bool, int, int64, uint, uint64, float64, and time.Duration.
// @group Typed getters
// @behavior readonly
//
// Example: typed defaults
//
//	_ = os.Setenv("WORKERS", "0")
//	fmt.Println(env.Value("WORKERS", 4))
//	// 0
//	_ = os.Unsetenv("HTTP_TIMEOUT")
//	fmt.Println(env.Value("HTTP_TIMEOUT", 5*time.Second))
//	// 5s
//	_ = os.Setenv("MAIL_ENABLED", "off")
//	mail := env.WithPrefix("MAIL")
//	fmt.Println(env.Value(mail.Key("ENABLED"), true))
//	// false
func Value[T scalar](key string, fallback T) T {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	var value any
	var err error
	switch any(fallback).(type) {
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
		return fallback
	}
	return value.(T)
}
