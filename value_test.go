package env_test

import (
	"testing"
	"time"

	"goforj.dev/env/v2"
)

// TestValue covers type inference, invalid input and explicit zero values for each scalar.
func TestValue(t *testing.T) {
	checkValue(t, " workers ", "none", " workers ", "")
	checkValue(t, " off ", true, false, "not-bool")
	checkValue(t, "0", 4, 0, "1.5")
	checkValue(t, "-12", int64(8), int64(-12), "9223372036854775808")
	checkValue(t, "12", uint(3), uint(12), "-1")
	checkValue(t, "18446744073709551615", uint64(12), ^uint64(0), "18446744073709551616")
	checkValue(t, "0.25", 0.5, 0.25, "1e999")
	checkValue(t, "250ms", time.Second, 250*time.Millisecond, "123")
}

// checkValue keeps the fallback and result types identical at compile time.
func checkValue[T string | bool | int | int64 | uint | uint64 | float64 | time.Duration](t *testing.T, raw string, fallback, want T, invalid string) {
	t.Helper()
	key := env.WithPrefix("TEST").Key("VALUE")
	for _, tc := range []struct {
		raw  string
		want T
	}{{raw, want}, {"", fallback}, {invalid, fallback}} {
		t.Setenv(key, tc.raw)
		if got := env.Value(key, fallback); got != tc.want {
			t.Fatalf("Value(%q, %T) = %v, want %v", tc.raw, fallback, got, tc.want)
		}
	}
}
