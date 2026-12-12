package env

import (
	"strconv"
	"strings"
)

// parseBool extends Go's boolean vocabulary with common environment configuration forms.
func parseBool(value string) (bool, error) {
	value = strings.TrimSpace(value)
	switch strings.ToLower(value) {
	case "yes", "on":
		return true, nil
	case "no", "off":
		return false, nil
	default:
		return strconv.ParseBool(value)
	}
}

// GetSlice splits a comma-separated string into a []string with trimming.
// @group Typed getters
// @behavior readonly
//
// Example: trimmed addresses
//
//	_ = os.Setenv("PEERS", "10.0.0.1, 10.0.0.2")
//	peers := env.GetSlice("PEERS", "")
//	env.Dump(peers)
//	// #[]string [
//	//  0 => "10.0.0.1" #string
//	//  1 => "10.0.0.2" #string
//	// ]
//
// Example: empty becomes empty slice
//
//	os.Unsetenv("PEERS")
//	peers = env.GetSlice("PEERS", "")
//	env.Dump(peers)
//	// #[]string []
func GetSlice(key, fallback string) []string {
	val := Get(key, fallback)
	if val == "" {
		return []string{}
	}

	parts := strings.Split(val, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

// GetMap parses trimmed key=value pairs separated by commas into a map.
// @group Typed getters
// @behavior readonly
//
// Example: parse throttling config
//
//	_ = os.Setenv("LIMITS", "read=10, write=5, burst=20")
//	limits := env.GetMap("LIMITS", "")
//	env.Dump(limits)
//	// #map[string]string [
//	//  "burst" => "20" #string
//	//  "read"  => "10" #string
//	//  "write" => "5" #string
//	// ]
//
// Example: returns empty map when unset or blank
//
//	os.Unsetenv("LIMITS")
//	limits = env.GetMap("LIMITS", "")
//	env.Dump(limits)
//	// #map[string]string []
func GetMap(key, fallback string) map[string]string {
	return parseStringMap(Get(key, fallback))
}

// parseStringMap applies GetMap's permissive format without consulting process state.
func parseStringMap(val string) map[string]string {
	m := map[string]string{}

	if strings.TrimSpace(val) == "" {
		return m
	}

	pairs := strings.Split(val, ",")
	for _, p := range pairs {
		kv := strings.SplitN(strings.TrimSpace(p), "=", 2)
		if len(kv) == 2 {
			name := strings.TrimSpace(kv[0])
			if name == "" {
				continue
			}
			m[name] = strings.TrimSpace(kv[1])
		}
	}

	return m
}

// GetMapInt parses key=int pairs separated by commas into a map.
// Invalid, missing, or non-positive values fall back to defaultValue.
// @group Typed getters
// @behavior readonly
//
// Example: parse worker queue weights
//
//	_ = os.Setenv("QUEUE_WEIGHTS", "critical=6, default=3, low=1")
//	weights := env.GetMapInt("QUEUE_WEIGHTS", "", 1)
//	env.Dump(weights)
//	// #map[string]int [
//	//  "critical" => 6 #int
//	//  "default"  => 3 #int
//	//  "low"      => 1 #int
//	// ]
//
// Example: invalid values use defaultValue
//
//	os.Unsetenv("QUEUE_WEIGHTS")
//	weights = env.GetMapInt("QUEUE_WEIGHTS", "critical=,default=0,low=nope,misc", 2)
//	env.Dump(weights)
//	// #map[string]int [
//	//  "critical" => 2 #int
//	//  "default"  => 2 #int
//	//  "low"      => 2 #int
//	//  "misc"     => 2 #int
//	// ]
func GetMapInt(key, fallback string, defaultValue int) map[string]int {
	val := Get(key, fallback)
	m := map[string]int{}

	if defaultValue <= 0 {
		defaultValue = 1
	}

	if strings.TrimSpace(val) == "" {
		return m
	}

	pairs := strings.Split(val, ",")
	for _, p := range pairs {
		entry := strings.TrimSpace(p)
		if entry == "" {
			continue
		}

		kv := strings.SplitN(entry, "=", 2)
		name := strings.TrimSpace(kv[0])
		if name == "" {
			continue
		}

		parsed := defaultValue
		if len(kv) == 2 {
			if n, err := strconv.Atoi(strings.TrimSpace(kv[1])); err == nil && n > 0 {
				parsed = n
			}
		}

		m[name] = parsed
	}

	return m
}

// GetEnum returns the environment value when allowed and fallback otherwise.
// @group Typed getters
// @behavior readonly
//
// The fallback is returned as supplied and does not need to appear in allowed.
//
// Example: accept only staged environments
//
//	_ = os.Setenv("APP_ENV", "production")
//	appEnv := env.GetEnum("APP_ENV", "local", []string{"local", "staging", "production"})
//	env.Dump(appEnv)
//	// #string "production"
//
// Example: fallback when unset
//
//	os.Unsetenv("APP_ENV")
//	appEnv = env.GetEnum("APP_ENV", "local", []string{"local", "staging", "production"})
//	env.Dump(appEnv)
//	// #string "local"
func GetEnum(key, fallback string, allowed []string) string {
	val := Get(key, fallback)
	for _, a := range allowed {
		if val == a {
			return val
		}
	}
	return fallback
}
