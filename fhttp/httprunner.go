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

package fhttp

import (
	"context"
	"sync"

	"fortio.org/fortio/periodic"
	"fortio.org/fortio/stats"
)

// Most of the code in this file is the library-fication of code originally
// in cmd/fortio/main.go

// HTTPRunnerResults is the aggregated result of an HTTPRunner.
// Also is the internal type used per thread/goroutine.
type HTTPRunnerResults struct {
	periodic.RunnerResults
	client     Fetcher
	RetCodes   map[int]int64
	IPCountMap map[string]int // TODO: Move it to a shared results struct where all runner should have this field
	// internal type/data
	sizes       *stats.Histogram
	headerSizes *stats.Histogram
	// exported result
	HTTPOptions
	Sizes       *stats.HistogramData
	HeaderSizes *stats.HistogramData
	Sockets     []int64
	SocketCount int64
	// Connection Time stats
	ConnectionStats *stats.HistogramData
	// HTTP status code to abort the run on (-1 for connection or other socket error)
	AbortOn int
	aborter *periodic.Aborter
}

// Run tests HTTP request fetching. Main call being run at the target QPS.
// To be set as the Function in RunnerOptions.
func (httpstate *HTTPRunnerResults) Run(ctx context.Context, t periodic.ThreadID) (bool, string) {
	_ = "STUB: not implemented"
	return false, ""
}

// HTTPRunnerOptions includes the base RunnerOptions plus HTTP specific
// options.
type HTTPRunnerOptions struct {
	periodic.RunnerOptions
	HTTPOptions               // Need to call Init() to initialize
	Profiler           string // file to save profiles to. defaults to no profiling
	AllowInitialErrors bool   // whether initial errors don't cause an abort
	// Which status code cause an abort of the run (default 0 = don't abort; reminder -1 is returned for socket errors)
	AbortOn int
}

func NewErrorResult(o *HTTPRunnerOptions, message string, err error) *HTTPRunnerResults {
	_ = "STUB: not implemented"
	return nil
}

// 2 points to generate a big red block when visualized in browse UI.

// RunHTTPTest runs an HTTP test and returns the aggregated stats.
//
//nolint:funlen, gocognit, gocyclo, maintidx // yeah it's long and complex, but it does a lot of things.
func RunHTTPTest(o *HTTPRunnerOptions) (*HTTPRunnerResults, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Set both connect histogram params when Resolution isn't set explicitly on the HTTP options
// (that way you can set the offset to 0 in connect and to something else for the call)

// can change during run for c > 2 n

// Important as the default value is set from nil to stdout inside NewPeriodicRunner

// First build all the clients sequentially. This ensures we do not have data races when
// constructing requests.

// Temp mutate the option so each client gets a logging id

// Create a client (and transport) and connect once for each 'thread'

// nil check on interface doesn't work

// virtual/fake start so when we use the start chan later to wait it doesn't hang

// Setup the stats for each 'thread'

// TODO avoid copy pasta with grpcrunner

// get up-to-date statistics

// Connection stats, aggregated

// Numthreads may have reduced:

// But we also must cleanup all the created clients.

// Get the report on the IP address each thread use to send traffic

// next 2 in 1 (long) line:

// Q: is there some copying each time stats[i] is used?

// Sort the ip address form largest to smallest based on its usage count

// Cleanup state: (original num thread)

// An errgroup is a collection of goroutines working on subtasks that are part of
// the same overall task.
type errgroup struct {
	wg sync.WaitGroup

	errOnce sync.Once
	err     error
}

// Wait blocks until all function calls from the Go method have returned, then
// returns the first non-nil error (if any) from them.
func (g *errgroup) Wait() error { _ = "STUB: not implemented"; return nil }

// Go calls the given function in a new goroutine.
//
// The first call to return a non-nil error cancels the group; its error will be
// returned by Wait.
func (g *errgroup) Go(f func() error) { _ = "STUB: not implemented"; return }
