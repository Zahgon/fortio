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

// Package periodic for fortio (from greek for load) is a set of utilities to
// run a given task at a target rate (qps) and gather statistics - for instance
// HTTP requests.
//
// The main executable using the library is fortio, but there
// is also ../histogram to use the stats from the command line and ../echosrv
// as a very light HTTP server that can be used to test proxies etc like
// the Istio components.
package periodic // import "fortio.org/fortio/periodic"

import (
	"context"
	"io"
	"os"
	"sync"
	"time"

	"fortio.org/fortio/jrpc"
	"fortio.org/fortio/stats"
)

// DefaultRunnerOptions are the default values for options (do not mutate!).
// This is only useful for initializing flag default values.
// You do not need to use this directly, you can pass a newly created
// RunnerOptions and 0 valued fields will be reset to these defaults.
var DefaultRunnerOptions = RunnerOptions{
	QPS:         8,
	Duration:    5 * time.Second,
	NumThreads:  4,
	Percentiles: []float64{90.0},
	Resolution:  0.001, // milliseconds
}

type ThreadID int

// Runnable are the function to run periodically.
type Runnable interface {
	// Run returns a boolean, true for normal/success, false otherwise.
	// with details being an optional string that can be put in the access logs.
	// Statistics are split into two sets.
	Run(ctx context.Context, id ThreadID) (status bool, details string)
}

// MakeRunners creates an array of NumThreads identical Runnable instances
// (for the (rare/test) cases where there is no unique state needed).
func (r *RunnerOptions) MakeRunners(rr Runnable) { _ = "STUB: not implemented"; return }

// ReleaseRunners clear the runners state.
func (r *RunnerOptions) ReleaseRunners() { _ = "STUB: not implemented"; return }

// Aborter is the object controlling Abort() of the runs.
type Aborter struct {
	sync.Mutex
	StopChan      chan struct{}
	StartChan     chan bool // Used to signal actual start of the run. Also (re)used in rapi/ to signal completion of the Run().
	hasStarted    bool
	stopRequested bool
}

// String returns a string representation of the Aborter.
// Note this can cause data race if called without holding the lock. TODO: maybe use reentrant lock. but this is for debug only.
func (a *Aborter) String() string { _ = "STUB: not implemented"; return "" }

// Abort signals all the go routine of this run to stop.
// Implemented by closing the shared channel. The lock is to make sure
// we close it exactly once to avoid go panic.
// If wait is true, waits for the run to be started before closing.
func (a *Aborter) Abort(wait bool) { _ = "STUB: not implemented"; return }

// Already done

// shouldn't block/hang, just purging/resetting - but another aborter (line 137 might have consumed it already)

// Wait & not started case:

// RecordStart records the start of the run. (used by httprunner in error cases to fake start so rapi stop and wait can work).
func (a *Aborter) RecordStart() (chan struct{}, bool) { _ = "STUB: not implemented"; return nil, false }

// need a copy to not race with assignment to nil

// Reset returns the aborter to original state, for (unit test) reuse.
// Note that it doesn't recreate the closed stop chan.
func (a *Aborter) Reset() {
	_ = "STUB: not implemented"

	// Clear the "started" if we would get reused
	return
}

// NewAborter makes a new Aborter and initialize its StopChan.
// The pointer should be shared. The structure is NoCopy.
func NewAborter() *Aborter { _ = "STUB: not implemented"; return nil }

// RunnerOptions are the parameters to the PeriodicRunner.
type RunnerOptions struct {
	// Type of run (to be copied into results)
	RunType string
	// Array of objects to run in each thread (use MakeRunners() to clone the same one)
	Runners []Runnable `json:"-"`
	// At which (target) rate to run the Runners across NumThreads.
	QPS float64
	// How long to run the test for. Unless Exactly is specified.
	Duration time.Duration
	// Note that this actually maps to gorountines and not actual threads,
	// but threads seems like a more familiar name to use for non go users
	// and in a benchmarking context
	NumThreads int
	// List of percentiles to calculate.
	Percentiles []float64
	// Divider to apply to duration data in seconds. Defaults to 0.001 or 1 millisecond.
	Resolution float64
	// Where to write the textual version of the results, defaults to stdout
	Out io.Writer `json:"-"`
	// Extra data to be copied back to the results (to be saved/JSON serialized)
	Labels string
	// Aborter to interrupt a run. Will be created if not set/left nil. Or you
	// can pass your own. It is very important this is a pointer and not a field
	// as RunnerOptions themselves get copied while the channel and lock must
	// stay unique (per run).
	Stop *Aborter `json:"-"`
	// Mode where an exact number of iterations is requested. Default (0) is
	// to not use that mode. If specified Duration is not used.
	Exactly int64
	// When multiple clients are used to generate requests, they tend to send
	// requests very close to one another, causing a thundering herd problem
	// Enabling jitter (+/-10%) allows these requests to be de-synchronized
	// When enabled, it is only effective in the '-qps' mode.
	Jitter bool
	// When multiple clients are used to generate requests, they tend to send
	// requests very close to one another, causing a thundering herd problem
	// Enabling uniform causes the requests between connections to be uniformly staggered.
	// When enabled, it is only effective in the '-qps' mode.
	Uniform bool
	// Optional run id; used by the server to identify runs.
	RunID int64
	// Optional Offset Duration; to offset the histogram function duration
	Offset time.Duration
	// Optional AccessLogger to log every request made. See AddAccessLogger.
	AccessLogger AccessLogger `json:"-"`
	// No catch-up: if true we will do exactly the requested QPS and not try to catch up if the target is temporarily slow.
	NoCatchUp bool
	// Unique 96 character ID used as reference to saved JSON file. Created during Normalize().
	ID string
	// Time the object got first normalized, used to generate the unique ID above.
	genTime *time.Time
}

// RunnerResults encapsulates the actual QPS observed and duration histogram.
type RunnerResults struct {
	RunType           string
	Labels            string
	StartTime         time.Time
	RequestedQPS      string
	RequestedDuration string // String version of the requested duration or exact count
	ActualQPS         float64
	ActualDuration    time.Duration
	NumThreads        int
	Version           string
	// DurationHistogram all the Run. If you want to exclude the error cases; subtract ErrorsDurationHistogram to each bucket.
	DurationHistogram *stats.HistogramData
	// ErrorsDurationHistogram is the durations of the error (Run returning false) cases.
	ErrorsDurationHistogram *stats.HistogramData
	Exactly                 int64 // Echo back the requested count
	Jitter                  bool
	Uniform                 bool
	NoCatchUp               bool
	RunID                   int64 // Echo back the optional run id
	AccessLoggerInfo        string
	// Same as RunnerOptions ID:  Unique 96 character ID used as reference to saved JSON file. Created during Normalize().
	ID string
	// If the run doesn't even start because of for instance an invalid host name, this will be set (all omitted on success)
	jrpc.ServerReply
}

// HasRunnerResult is the interface implicitly implemented by HTTPRunnerResults
// and GrpcRunnerResults, so the common results can be extracted irrespective
// of the type.
type HasRunnerResult interface {
	Result() *RunnerResults
}

// Result returns the common RunnerResults.
func (r *RunnerResults) Result() *RunnerResults {
	_ = "STUB: not implemented"

	// PeriodicRunner let's you exercise the Function at the given QPS and collect
	// statistics and histogram about the run.
	return nil
}

type PeriodicRunner interface { //nolint:revive // stutter is ok for this (can't break api anyway).
	// Starts the run. Returns actual QPS and Histogram of function durations.
	Run() RunnerResults
	// Returns the options normalized by constructor - do not mutate
	// (where is const when you need it...)
	Options() *RunnerOptions
}

// Unexposed implementation details for PeriodicRunner.
type periodicRunner struct {
	RunnerOptions
}

var (
	gAbortChan       chan os.Signal
	gOutstandingRuns int64
	gAbortMutex      sync.Mutex
)

// Normalize initializes and normalizes the runner options. In particular it sets
// up the channel that can be used to interrupt the run later.
// Once Normalize is called, if Run() is skipped, Abort() must be called to
// cleanup the watchers.
func (r *RunnerOptions) Normalize() { _ = "STUB: not implemented"; return }

// nil aborter (last normalization step:)

// need a copy to not race with assignment to nil

// nothing to do, stop happened

// Abort safely aborts the run by closing the channel and resetting that channel
// to nil under lock so it can be called multiple times and not create panic for
// already closed channel.
func (r *RunnerOptions) Abort() { _ = "STUB: not implemented"; return }

// internal version, returning the concrete implementation. logical std::move.
func newPeriodicRunner(opts *RunnerOptions) *periodicRunner { _ = "STUB: not implemented"; return nil }

// by default just copy the input params

// NewPeriodicRunner constructs a runner from input parameters/options.
// The options will be moved and normalized to the returned object, do
// not use the original options after this call, call Options() instead.
// Abort() must be called if Run() is not called.
// You can also keep a pointer to the original Aborter and use it, if needed.
func NewPeriodicRunner(params *RunnerOptions) PeriodicRunner {
	_ = "STUB: not implemented"
	return *new(PeriodicRunner)
}

// Options returns the options pointer.
func (r *periodicRunner) Options() *RunnerOptions { _ = "STUB: not implemented"; return nil }

// sort of returning this here

func (r *periodicRunner) runQPSSetup(extra string) (requestedDuration string, requestedQPS string, numCalls int64, leftOver int64) {
	_ = "STUB: not implemented"
	// r.Duration will be 0 if endless flag has been provided. Otherwise it will have the provided duration time.
	return "", "", 0, 0
}

// r.Exactly is > 0 if we use Exactly iterations instead of the duration.

// Always print that as we need ^C to interrupt, in that case the user need to notice

// else:

func (r *periodicRunner) runMaxQPSSetup(extra string) (requestedDuration string, numCalls int64, leftOver int64) {
	_ = "STUB: not implemented"
	// r.Duration will be 0 if endless flag has been provided. Otherwise it will have the provided duration time.
	return "", 0, 0
}

// r.Exactly is > 0 if we use Exactly iterations instead of the duration.

// Always log something when waiting for ^C

// else:

// Run starts the runner.
func (r *periodicRunner) Run() RunnerResults {
	_ = "STUB: not implemented" //nolint:funlen // long in part because of the repeat on the result initialization.
	return *new(RunnerResults)
}

// r.Exactly is > 0 if we use Exactly iterations instead of the duration.

// left over from r.Exactly / numThreads

// AccessLogger info check

// Histogram  and stats for Function duration - millisecond precision

// Histogram and stats for Sleep time (negative offset to capture <0 sleep in their own bucket):

// A bit ugly this is almost the same as the big init below in the normal not early abort case.

// The first thread gets to do the additional work

//nolint:nestif // yeah.

// Somewhat arbitrary percentage of time the sleep was behind so we
// may want to know more about the distribution of sleep time and warn the
// user.

// nothing

// Setup for reuse even if only unit tests are reusing runners

// AccessLoggerType is the possible formats of the access logger (ACCESS_JSON or ACCESS_INFLUX).
type AccessLoggerType int

const (
	// AccessJSON for JSON format of access log: {"latency":%f,"timestamp":%d,"thread":%d}.
	AccessJSON AccessLoggerType = iota
	// AccessInflux of influx format of access log.
	// https://docs.influxdata.com/influxdb/v2.2/reference/syntax/line-protocol/
	AccessInflux
)

func (t AccessLoggerType) String() string { _ = "STUB: not implemented"; return "" }

type fileAccessLogger struct {
	mu     sync.Mutex
	file   *os.File
	format AccessLoggerType
	info   string
}

// AccessLogger defines an interface to report a single request.
type AccessLogger interface {
	// Start is called just before each Run(). Can be used to start tracing spans for instance.
	// returns possibly updated context.
	Start(ctx context.Context, threadID ThreadID, iter int64, startTime time.Time) context.Context
	// Report is called just after each Run() to logs a single request.
	Report(ctx context.Context, threadID ThreadID, iter int64, startTime time.Time, latency float64, status bool, details string)
	Info() string
}

// AddAccessLogger adds an AccessLogger that writes to the provided file in the provided format.
func (r *RunnerOptions) AddAccessLogger(filePath, format string) error {
	_ = "STUB: not implemented"
	return nil
}

// Error already logged

// NewFileAccessLogger creates an AccessLogger that writes to the provided file in the provided format.
func NewFileAccessLogger(filePath, format string) (AccessLogger, error) {
	_ = "STUB: not implemented"
	return *new(AccessLogger), nil
}

// NewFileAccessLoggerByType creates an AccessLogger that writes to the file in the AccessLoggerType enum format.
func NewFileAccessLoggerByType(filePath string, accessType AccessLoggerType) (AccessLogger, error) {
	_ = "STUB: not implemented"
	return *new(AccessLogger), nil
}

// Start is called before each Run().
func (a *fileAccessLogger) Start(ctx context.Context, threadID ThreadID, iter int64, startTime time.Time) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// Report logs a single request to a file.
func (a *fileAccessLogger) Report(_ context.Context, thread ThreadID, iter int64, time time.Time,
	latency float64, status bool, details string,
) {
	_ = "STUB: not implemented"
	return
}

// https://docs.influxdata.com/influxdb/v2.2/reference/syntax/line-protocol/

// Info is used to print information about the logger.
func (a *fileAccessLogger) Info() string {
	_ = "STUB: not implemented"

	// runOne runs in 1 go routine (or main one when -c 1 == single threaded mode).
	//
	//nolint:gocognit, gocyclo // we should try to simplify it though.
	return ""
}

func runOne(id ThreadID, runnerChan chan struct{}, funcTimes, errTimes, sleepTimes *stats.Histogram,
	numCalls int64, start time.Time, r *periodicRunner,
) {
	_ = "STUB: not implemented"
	return
}

// When using uniform mode, we should wait a bit relative to our QPS and thread ID.
// For example, with 10 threads and 1 QPS, thread 8 should delay 0.7s.

// continue normal execution

// max speed test reached end:

// QPS mode:
// Do least 2 iterations, and the last one before bailing because of time

//nolint:fatcontext // only potentially mutate the original if there is an access logger (yes in the loop).

// if using QPS / pre calc expected call # mode:
//nolint:nestif // yup.

// expected exit for that mode

// This next line is tricky - such as for 2s duration and 1qps there is 1
// sleep of 2s between the 2 calls and for 3qps in 1sec 2 sleep of 1/2s etc

// Calculate the target elapsed when in endless execution

// Skip that request as we took too long

// continue normal execution

// NoCatchUp false or sleepDuration > 0

// Not using QPS

// continue to the next iteration

func formatDate(d *time.Time) string { _ = "STUB: not implemented"; return "" }

// getJitter returns a jitter time that is (+/-)10% of the duration t if t is >0.
func getJitter(t time.Duration) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// rounding to nearest instead of truncate

//nolint:gosec // trying to be fast not crypto secure here

// GenID creates and set the ID for the result: 96 bytes YYYY-MM-DD-HHmmSS_{RunID}_{alpha_labels}
// where RunID is the RunID if not 0.
// where alpha_labels is the filtered labels with only alphanumeric characters
// and all non alpha num replaced by _; truncated to 96 bytes.
func (r *RunnerOptions) GenID() { _ = "STUB: not implemented"; return }

// only 1 _ separator at a time
