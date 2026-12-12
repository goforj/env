//go:build ignore
// +build ignore

package main

import (
	"log"
	"time"

	"goforj.dev/env/v3"
)

type snapshot struct {
	APP_ENV           string
	IsLocal           bool
	IsStaging         bool
	IsProduction      bool
	IsTesting         bool
	IsTestingOrLocal  bool
	IsLocalOrStaging  bool
	Addr              string
	Debug             bool
	Port              int
	Limit             int64
	Workers           uint
	MaxItems          uint64
	Threshold         float64
	Timeout           time.Duration
	Peers             []string
	Limits            map[string]string
	AppEnvEnum        string
	OS                string
	Arch              string
	IsLinux           bool
	IsMac             bool
	IsWindows         bool
	IsBSD             bool
	IsUnix            bool
	IsContainerOS     bool
	IsDocker          bool
	IsDockerInDocker  bool
	IsDockerHost      bool
	IsContainer       bool
	IsKubernetes      bool
	IsHostEnvironment bool
}

// main keeps this combined example executable so cross-feature API drift fails during compilation.
func main() {
	// Load env files if present
	if err := env.Load(); err != nil {
		log.Fatalf("load env: %v", err)
	}

	s := snapshot{
		APP_ENV:           env.GetAppEnv(),
		IsLocal:           env.IsAppEnvLocal(),
		IsStaging:         env.IsAppEnvStaging(),
		IsProduction:      env.IsAppEnvProduction(),
		IsTesting:         env.IsAppEnvTesting(),
		IsTestingOrLocal:  env.IsAppEnvTestingOrLocal(),
		IsLocalOrStaging:  env.IsAppEnvLocalOrStaging(),
		Addr:              env.Get("ADDR", "127.0.0.1:8080"),
		Debug:             env.Get("DEBUG", false),
		Port:              env.Get("PORT", 3000),
		Limit:             env.Get("LIMIT", int64(1024)),
		Workers:           env.Get("WORKERS", uint(4)),
		MaxItems:          env.Get("MAX_ITEMS", uint64(5000)),
		Threshold:         env.Get("THRESHOLD", 0.75),
		Timeout:           env.Get("HTTP_TIMEOUT", 5*time.Second),
		Peers:             env.GetSlice("PEERS", "10.0.0.1,10.0.0.2"),
		Limits:            env.GetMap("LIMITS", "read=10,write=5"),
		AppEnvEnum:        env.GetEnum("APP_ENV", "local", []string{"local", "staging", "production"}),
		OS:                env.OS(),
		Arch:              env.Arch(),
		IsLinux:           env.IsLinux(),
		IsMac:             env.IsMac(),
		IsWindows:         env.IsWindows(),
		IsBSD:             env.IsBSD(),
		IsUnix:            env.IsUnix(),
		IsContainerOS:     env.IsContainerOS(),
		IsDocker:          env.IsDocker(),
		IsDockerInDocker:  env.IsDockerInDocker(),
		IsDockerHost:      env.IsDockerHost(),
		IsContainer:       env.IsContainer(),
		IsKubernetes:      env.IsKubernetes(),
		IsHostEnvironment: env.IsHostEnvironment(),
	}

	env.Dump(s)

	// Example dump output:
	// #main.snapshot {
	//  +APP_ENV          => "local" #string
	//  +IsLocal          => true #bool
	//  +IsStaging        => false #bool
	//  +IsProduction     => false #bool
	//  +IsTesting        => false #bool
	//  +IsTestingOrLocal => true #bool
	//  +IsLocalOrStaging => true #bool
	//  +Addr             => "127.0.0.1:8080" #string
	//  +Debug            => false #bool
	//  +Port             => 3000 #int
	//  +Limit            => 1024 #int64
	//  +Workers          => 4 #uint
	//  +MaxItems         => 5000 #uint64
	//  +Threshold        => 0.750000 #float64
	//  +Timeout          => 5s #time.Duration
	//  +Peers            => #[]string [
	//    0 => "10.0.0.1" #string
	//    1 => "10.0.0.2" #string
	//  ]
	//  +Limits => #map[string]string {
	//     read => "10" #string
	//     write => "5" #string
	//  }
	//  +AppEnvEnum        => "local" #string
	//  +OS                => "darwin" #string
	//  +Arch              => "arm64" #string
	//  +IsLinux           => false #bool
	//  +IsMac             => true #bool
	//  +IsWindows         => false #bool
	//  +IsBSD             => false #bool
	//  +IsUnix            => true #bool
	//  +IsContainerOS     => false #bool
	//  +IsDocker          => false #bool
	//  +IsDockerInDocker  => false #bool
	//  +IsDockerHost      => false #bool
	//  +IsContainer       => false #bool
	//  +IsKubernetes      => false #bool
	//  +IsHostEnvironment => true #bool
	// }

	time.Sleep(10 * time.Millisecond)
}
