// Copyright 2017 Fortio Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package cli was originally just fortio_main.go at the root of fortio.org/fortio
// now moved here it can be customized and reused in variants of fortio
// like fortiotel (fortio with opentelemetry).
package cli // import "fortio.org/fortio/cli"

// Do not add any external dependencies we want to keep fortio minimal.

import (
	"flag"

	"fortio.org/duration"
	"fortio.org/fortio/bincommon"
	"fortio.org/fortio/fnet"
	"fortio.org/fortio/periodic"
	"fortio.org/fortio/udprunner"
)

// fortio's help/args message.
func helpArgsString() string { _ = "STUB: not implemented"; return "" }

// Attention: every flag that is common to HTTP client goes to bincommon/
// for sharing between fortio and fcurl binaries

const (
	disabled = "disabled"
)

var (
	defaults = &periodic.DefaultRunnerOptions
	// Very small default so people just trying with random URLs don't affect the target.
	qpsFlag        = flag.Float64("qps", defaults.QPS, "Queries Per Seconds or 0 for no wait/max qps")
	numThreadsFlag = flag.Int("c", defaults.NumThreads, "Number of connections/goroutine/threads")
	// Only duration where "1d" for instance might be useful.
	durationFlag    = duration.Flag("t", defaults.Duration, "How long (`duration`) to run the test or 0 to run until ^C")
	percentilesFlag = flag.String("p", "50,75,90,99,99.9", "List of pXX to calculate")
	resolutionFlag  = flag.Float64("r", defaults.Resolution, "Resolution of the histogram lowest buckets in seconds")
	offsetFlag      = flag.Duration("offset", defaults.Offset, "Offset of the histogram data")
	goMaxProcsFlag  = flag.Int("gomaxprocs", 0, "Setting for runtime.GOMAXPROCS, < 1 doesn't change the default")
	profileFlag     = flag.String("profile", "", "write .cpu and .mem profiles to `file`")
	grpcFlag        = flag.Bool("grpc", false, "Use gRPC (health check by default, add -ping for ping) for load testing")
	grpcCompression = flag.Bool("grpc-compression", false, "Enable gRPC compression")
	echoPortFlag    = flag.String("http-port", "8080",
		"http-echo server port. Can be in the form of host:port, ip:port, `port` or /unix/domain/path or \""+disabled+"\".")
	tcpPortFlag = flag.String("tcp-port", "8078",
		"tcp-echo server port. Can be in the form of host:port, ip:port, `port` or /unix/domain/path or \""+disabled+"\".")
	udpPortFlag = flag.String("udp-port", "8078",
		"udp-echo server port. Can be in the form of host:port, ip:port, `port` or \""+disabled+"\".")
	udpAsyncFlag = flag.Bool("udp-async", false, "if true, udp echo server will use separate go routine to reply")
	grpcPortFlag = flag.String("grpc-port", fnet.DefaultGRPCPort,
		"grpc server port. Can be in the form of host:port, ip:port or `port` or /unix/domain/path or \""+disabled+
			"\" to not start the gRPC server.")
	echoDbgPathFlag = flag.String("echo-debug-path", "/debug",
		"http echo server `URI` for debug, empty turns off that part (more secure)")
	jsonFlag = flag.String("json", "",
		"JSON output to provided file `path` or '-' for stdout (empty = no json output, unless -a is used)")
	uiPathFlag = flag.String("ui-path", "/fortio/", "HTTP server `URI` for UI, empty turns off that part (more secure)")
	curlFlag   = flag.Bool("curl", false, "Just fetch the content once")
	labelsFlag = flag.String("labels", "",
		"Additional config data/labels to add to the resulting JSON, defaults to target URL and hostname")
	// do not remove the flag for backward compatibility.  Was absolute `path` to the dir containing the static files dir
	// which is now embedded in the binary thanks to that support in golang 1.16.
	_           = flag.String("static-dir", "", "Deprecated/unused `path`.")
	dataDirFlag = flag.String("data-dir", ".", "`Directory` where JSON results are stored/read")
	proxies     = make([]string, 0)
	httpMulties = make([]string, 0)

	allowInitialErrorsFlag = flag.Bool("allow-initial-errors", false, "Allow and don't abort on initial warmup errors")
	abortOnFlag            = flag.Int("abort-on", 0,
		"HTTP status code that if encountered aborts the run. e.g., 503 or -1 for socket errors.")
	autoSaveFlag = flag.Bool("a", false, "Automatically save JSON result with filename based on labels & timestamp")
	redirectFlag = flag.String("redirect-port", "8081", "Redirect all incoming traffic to https:// URL"+
		" (need ingress to work properly). Can be in the form of host:port, ip:port, `port` or \""+disabled+"\" to disable the feature.")
	exactlyFlag = flag.Int64("n", 0,
		"Run for exactly this number of calls instead of duration. Default (0) is to use duration (-t). "+
			"Default is 1 when used as gRPC ping count.")
	syncFlag         = flag.String("sync", "", "index.tsv or s3/gcs bucket XML `URL` to fetch at startup for server modes.")
	syncIntervalFlag = flag.Duration("sync-interval", 0, "Refresh the URL every given interval (default, no refresh)")

	baseURLFlag = flag.String("base-url", "",
		"base `URL` used as prefix for data/index.tsv generation. (when empty, the URL from the first request is used)")
	newMaxPayloadSizeKb = flag.Int("maxpayloadsizekb", fnet.MaxPayloadSize/fnet.KILOBYTE,
		"MaxPayloadSize is the maximum size of payload to be generated by the EchoHandler size= argument. In `Kbytes`.")

	// gRPC related flags
	// To get most debugging/tracing:
	// GODEBUG="http2debug=2" GRPC_GO_LOG_VERBOSITY_LEVEL=99 GRPC_GO_LOG_SEVERITY_LEVEL=info fortio grpcping -loglevel debug ...
	doHealthFlag   = flag.Bool("health", false, "gRPC ping client mode: use health instead of ping")
	doPingLoadFlag = flag.Bool("ping", false, "gRPC load test: use ping instead of health")
	healthSvcFlag  = flag.String("healthservice", "", "which service string to pass to health check")
	pingDelayFlag  = flag.Duration("grpc-ping-delay", 0, "gRPC ping delay in response")
	streamsFlag    = flag.Int("s", 1, "Number of streams per gRPC connection")
	grpcMethodFlag = flag.String("grpc-method", "",
		"Fully-qualified gRPC method to call (Service/Method). Service must have reflection enabled.")

	maxStreamsFlag = flag.Uint("grpc-max-streams", 0,
		"MaxConcurrentStreams for the gRPC server. Default (0) is to leave the option unset.")
	jitterFlag    = flag.Bool("jitter", false, "set to true to de-synchronize parallel clients' by 10%")
	uniformFlag   = flag.Bool("uniform", false, "set to true to de-synchronize parallel clients' requests uniformly")
	nocatchupFlag = flag.Bool("nocatchup", false,
		"set to exact fixed qps and prevent fortio from trying to catchup when the target fails to keep up temporarily")
	// nc mode flag(s).
	ncDontStopOnCloseFlag = flag.Bool("nc-dont-stop-on-eof", false, "in netcat (nc) mode, don't abort as soon as remote side closes")
	// Mirror origin global setting (should be per destination eventually).
	mirrorOriginFlag = flag.Bool("multi-mirror-origin", true, "Mirror the request URL to the target for multi proxies (-M)")
	multiSerialFlag  = flag.Bool("multi-serial-mode", false, "Multi server (-M) requests one at a time instead of parallel mode")
	udpTimeoutFlag   = flag.Duration("udp-timeout", udprunner.UDPTimeOutDefaultValue, "Udp timeout")

	accessLogFileFlag = flag.String("access-log-file", "",
		"file `path` to log all requests to. Maybe have performance impacts")
	accessLogFileFormat = flag.String("access-log-format", "json",
		"`format` for access log. Supported values: [json, influx]")
	calcQPS = flag.Bool("calc-qps", false, "Calculate the qps based on number of requests (-n) and duration (-t)")
	pprofOn = flag.Bool("pprof", false, "Enable pprof HTTP endpoint in the Web UI handler server")
)

// serverArgCheck always returns true after checking arguments length.
// so it can be used with isServer = serverArgCheck() below.
func serverArgCheck() bool { _ = "STUB: not implemented"; return false }

//nolint:funlen // maybe move the server section to a separate function but it's also fairly short anyway for all the modes.
func FortioMain(hook bincommon.FortioHook) int { _ = "STUB: not implemented"; return 0 }

// flag unique to fortio script

// Install the (fortiotel) hook if any.

// Use the new [fortio.org/cli] package to handle usage, arguments and flags parsing.

// fortiotel presets this.

// because `fortio server`s don't take any args
// for load, curl, script etc... subcommands.
// will Exit if there were arguments/flags errors.

// remove trailing slash and other whitespace

// error already logged

// error already logged

func percList() (percList []float64) { _ = "STUB: not implemented"; return nil }

func serverLoop(sync string) {
	_ = "STUB: not implemented"
	// To get a start time log/timestamp in the logs
	return
}

func startProxies() int { _ = "STUB: not implemented"; return 0 }

func fortioNC() { _ = "STUB: not implemented"; return }

/* stop when server closes connection */

// already logged, but exit with error back to shell/caller

//nolint:funlen // maybe refactor/shorten later.
func fortioLoad(justCurl bool, percList []float64) { _ = "STUB: not implemented"; return }

// RunnerOptions are not used, just to call hook for HTTP options for fortiotel curl case

// TODO possibly use translated <=0 to "max" from results/options normalization in periodic/

// Infinite mode is determined by having a negative duration value

// 0==uninitialized struct == default duration, -1 (0 for flag) is max

// Error already logged.

//nolint:nestif // but probably should breakup this function

//nolint:gosec // the filename is indeed potentially user provided.

func grpcClient() { _ = "STUB: not implemented"; return }

// already logged

// already logged

// httpHeader2grpcMetadata converts md's key to lowercase and filter invalid key.
func httpHeader2grpcMetadata(headers map[string][]string) map[string][]string {
	_ = "STUB: not implemented"
	return nil
}

// shouldn't set for grpc
