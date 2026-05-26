// Copyright 2021 Fortio Authors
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

package udprunner

import (
	"context"
	"errors"
	"net"
	"time"

	"fortio.org/fortio/periodic"
)

// TODO: this quite the search and replace udp->udp from tcprunner/ - refactor?

var UDPTimeOutDefaultValue = 750 * time.Millisecond

type UDPResultMap map[string]int64

// RunnerResults is the aggregated result of an UDPRunner.
// Also is the internal type used per thread/goroutine.
type RunnerResults struct {
	periodic.RunnerResults
	UDPOptions
	RetCodes      UDPResultMap
	SocketCount   int
	BytesSent     int64
	BytesReceived int64
	client        *UDPClient
	aborter       *periodic.Aborter
}

// Run tests UDP request fetching. Main call being run at the target QPS.
// To be set as the Function in RunnerOptions.
func (udpstate *RunnerResults) Run(_ context.Context, t periodic.ThreadID) (bool, string) {
	_ = "STUB: not implemented"
	return false, ""
}

// UDPOptions are options to the UDPClient.
type UDPOptions struct {
	Destination string
	Payload     []byte // what to send (and check)
	ReqTimeout  time.Duration
}

// RunnerOptions includes the base RunnerOptions plus UDP specific
// options.
type RunnerOptions struct {
	periodic.RunnerOptions
	UDPOptions // Need to call Init() to initialize
}

// UDPClient is the client used for UDP echo testing.
type UDPClient struct {
	buffer        []byte
	req           []byte
	dest          net.Addr
	socket        net.Conn
	connID        int // 0-9999
	messageCount  int64
	bytesSent     int64
	bytesReceived int64
	socketCount   int
	destination   string
	doGenerate    bool
	reqTimeout    time.Duration
}

var (
	// UDPURLPrefix is the URL prefix for triggering UDP load.
	UDPURLPrefix = "udp://"
	// UDPStatusOK is the map key on success.
	UDPStatusOK  = "OK"
	errTimeout   = errors.New("timeout")
	errShortRead = errors.New("short read")
	errLongRead  = errors.New("bug: long read")
	errMismatch  = errors.New("read not echoing writes")
)

// NewUDPClient creates and initialize and returns a client based on the UDPOptions.
func NewUDPClient(o *UDPOptions) (*UDPClient, error) { _ = "STUB: not implemented"; return nil, nil }

// len(nil) array is also valid and 0

func (c *UDPClient) connect() (net.Conn, error) {
	_ = "STUB: not implemented"
	return *new(net.Conn), nil
}

//nolint:noctx // TODO have contexts and not just abort channel.

func (c *UDPClient) Fetch() ([]byte, error) {
	_ = "STUB: not implemented"
	// Connect or reuse existing socket:
	return nil, nil
}

// because of error returns and single retry

// Send the request:

// TODO write directly in buffer to avoid generating garbage for GC to clean

// it's ok for the (idle) socket to die once, auto reconnect:

// recurse once

// assert that len(c.buffer) == len(c.req)

// reuse on success

// Close closes the last connection and returns the total number of sockets used for the run.
func (c *UDPClient) Close() int { _ = "STUB: not implemented"; return 0 }

// RunUDPTest runs a UDP test and returns the aggregated stats.
// Some refactoring to avoid copy-pasta between the now 3 runners would be good.
func RunUDPTest(o *RunnerOptions) (*RunnerResults, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Important as the default value is set from nil to stdout inside NewPeriodicRunner

// Create a client (and transport) and connect once for each 'thread'

// Set up the stats for each 'thread'

// Numthreads may have reduced, but it should be ok to accumulate 0s from
// unused ones. We also must clean up all the created clients.

// Cleanup state:
