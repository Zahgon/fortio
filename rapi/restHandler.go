// Copyright 2022 Fortio Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package rapi provides a remote API to trigger load tests package (REST API).
package rapi // import "fortio.org/fortio/rapi"

import (
	"net/http"
	"sync"

	"fortio.org/fortio/bincommon"
	"fortio.org/fortio/fhttp"
	"fortio.org/fortio/jrpc"
	"fortio.org/fortio/periodic"
)

const (
	RestRunURI    = "rest/run"
	RestStatusURI = "rest/status"
	RestStopURI   = "rest/stop"
	RestDNS       = "rest/dns"
	ModeGRPC      = "grpc"
)

type StateEnum int

const (
	StateUnknown StateEnum = iota
	StatePending
	StateRunning
	StateStopping
	StateStopped
)

func (se StateEnum) String() string { _ = "STUB: not implemented"; return "" }

type Status struct {
	RunID         int64
	State         StateEnum
	RunnerOptions *periodic.RunnerOptions
	aborter       *periodic.Aborter
}

type StatusMap map[int64]*Status

var (
	uiRunMapMutex = &sync.Mutex{}
	id            int64
	runs          = make(StatusMap)
	// Directory where results are written to/read from.
	dataDir string
	// DefaultPercentileList is the default percentiles when not otherwise specified.
	DefaultPercentileList []float64
	// Hook to install OTEL or other options.
	hook bincommon.FortioHook
)

// SetHook is called by main() to set the hook for fortiotel.
func SetHook(h bincommon.FortioHook) {
	_ = "STUB: not implemented"

	// CallHook is the hook used to allow Fortiotel or other hook to be called to modify options before the run starts.
	return
}

func CallHook(httpopts *fhttp.HTTPOptions, ro *periodic.RunnerOptions) {
	_ = "STUB: not implemented"
	return
}

// AsyncReply is returned when async=on is passed.
type AsyncReply struct {
	jrpc.ServerReply
	RunID int64
	Count int
	// Object ID to retrieve results (only usable if save=on).
	// Also returned when using stop as long as exactly 1 run is stopped.
	ResultID string
	// Result URL, constructed from the ResultID and the incoming request URL, if available.
	ResultURL string
}

type StatusReply struct {
	jrpc.ServerReply
	Statuses StatusMap
}

type DNSReply struct {
	jrpc.ServerReply
	Name string
	IPv4 []string
	IPv6 []string
}

// Error writes serialized ServerReply marked as error, to the writer.
func Error(w http.ResponseWriter, msg string, err error) {
	_ = "STUB: not implemented"

	// async mode: nothing to reply
	return
}

// GetConfigAtPath deserializes the bytes as JSON and
// extracts the map at the given path (only supports simple expression):
// . is all the JSON
// .foo.bar.blah will extract that part of the tree.
func GetConfigAtPath(path string, data []byte) (map[string]any, error) {
	_ = "STUB: not implemented"
	// that's what Unmarshal does anyway if you pass interface{} var, skips a cast even for dynamic/unknown json
	return nil, nil
}

// recurse on the requested path.
func getConfigAtPath(path string, m map[string]any) (map[string]any, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// FormValue gets the value from the query arguments/URL parameter or from the
// provided map (JSON data).
func FormValue(r *http.Request, json map[string]any, key string) string {
	_ = "STUB: not implemented"
	// query args have priority
	return ""
}

// When called from uihandler we don't have a JSON map.

// RESTRunHandler is API version of UI submit handler.
// TODO: refactor common option/args/flag parsing between uihandler.go and this.
func RESTRunHandler(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented" //nolint:funlen // long function, but it does a lot of things.
	return
}

// must be done before calling FormValue

// JSON input and deserialize options from that path, e.g., for flagger:
// JSONPath=.metadata

// will be 0 if empty, which is handled by runner and opts

// to be normalized in init, 0 is replaced by default value (for all runners)
// We don't call Init because this could be a tcp:// or udp:// url. Was httpopts = httpopts.Init(url) - fixes #651

// Set the connection reuse range.

// really an if, but using while to break out without else below

// Needed to reply the id, will be reused in Normalize() later as already set
// but we also do it early even for sync case so that the id is available to save JSON
// in case of init error.

//nolint:errcheck,contextcheck // all cases handled inside for rapi callers. async code with our own aborter
// returned values are for the ui/uihandler.go caller.

//nolint:errcheck,contextcheck // all cases handled inside for rapi callers. aborter handles context.

// Run executes the run (can be called async or not, writer is nil for async mode).
// API is a bit awkward to be compatible with both this new now main REST code but
// also the old one in ui/uihandler.go.
func Run(w http.ResponseWriter, r *http.Request, jd map[string]any,
	runner, url string, ro *periodic.RunnerOptions, httpopts *fhttp.HTTPOptions, htmlMode bool,
) (periodic.HasRunnerResult, string, []byte, error) {
	_ = "STUB: not implemented"
	return *new(periodic.HasRunnerResult), "", nil, nil
}

// TODO: ReqTimeout: timeout

// TODO: copy pasta from fortio_main

// TODO: copy pasta from fortio_main

//nolint:gocritic // gocritic doesn't know fortio's log.Fatalf does pani

// async or HTML but nil w (no JSON output): no result to output

// Already set in API mode but not in HTML mode

// RESTStatusHandler will print the state of the runs.
func RESTStatusHandler(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// RESTStopHandler is the API to stop a given run by runid or all the runs if unspecified/0.
func RESTStopHandler(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// StopByRunID stops all the runs if passed 0 or the runid provided.
// if wait is true, waits for the run to actually end (single only).
func StopByRunID(runid int64, wait bool) (int, string) { _ = "STUB: not implemented"; return 0, "" }

// Stop all

// We'll let Run() do the actual removal

// if we stopped more than 1 don't mislead that we have the file IDs

// else: Stop one

// We leave it in the map and let the original Run() remove itself once it actually ends

func RemoveRun(id int64) {
	_ = "STUB: not implemented"

	// If we kept the entries we'd set it to StateStopped
	return
}

func RESTDNSHandler(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// AddHandlers adds the REST API handlers for run, status and stop.
// uiPath must end with a /.
func AddHandlers(mux *http.ServeMux, baseurl, uiPath, datadir string) {
	_ = "STUB: not implemented"
	return
}

// SaveJSON save JSON bytes to give file name (.json) in data-path dir.
func SaveJSON(name string, json []byte) string { _ = "STUB: not implemented"; return "" }

//nolint:gosec // we do want 644

// Return the relative path from the /fortio/ UI

func NextRunID() int64 { _ = "STUB: not implemented"; return 0 }

// start at 1 as 0 means interrupt all

// UpdateRun must be called exactly once for each runner. Responsible for normalization (abort channel setup)
// and making sure the options object returned in status is same as the actual one.
// Note that the Aborter/Stop field is being "moved" into the runner when making the concrete runner
// and cleared from the original options object so we need to keep our own copy of the aborter pointer.
// See newPeriodicRunner. Note this is arguably not the best behavior design/could be changed.
func UpdateRun(ro *periodic.RunnerOptions) *periodic.Aborter { _ = "STUB: not implemented"; return nil }

// This would be a bug so we crash:

// save the aborter before it gets cleared in newPeriodicRunner.

func GetRun(id int64) *Status { _ = "STUB: not implemented"; return nil }

// TODO: race: need to copy because the pointers to options can be changed by the runners

// GetAllRuns returns a copy of the status map
// (note maps are always reference types, so no copy is done when returning the map value).
func GetAllRuns() StatusMap {
	_ = "STUB: not implemented"
	// make a copy - we could use the hint of the size, but that would require locking
	return *new(StatusMap)
}

// RunMetrics returns the number of currently running runs as well as the total runs so far.
// acquire the lock once (per scrape) for all stats.
func RunMetrics() (int, int64) { _ = "STUB: not implemented"; return 0, 0 }

func SetDataDir(datadir string) { _ = "STUB: not implemented"; return }

func GetDataDir() string { _ = "STUB: not implemented"; return "" }
