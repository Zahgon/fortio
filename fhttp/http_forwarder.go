// Copyright 2020 Fortio Authors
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

// Tee off traffic

package fhttp // import "fortio.org/fortio/fhttp"

import (
	"io"
	"net"
	"net/http"
	"net/textproto"
)

var (
	// EnvoyRequestID is the header set by envoy and we need to propagate for distributed tracing.
	EnvoyRequestID = textproto.CanonicalMIMEHeaderKey("x-request-id")
	// TraceHeader is the single aggregated open tracing header to propagate when present.
	TraceHeader = textproto.CanonicalMIMEHeaderKey("b3")
	// TraceHeadersPrefix is the prefix for the multi header version of open zipkin.
	TraceHeadersPrefix = textproto.CanonicalMIMEHeaderKey("x-b3-")
)

// TargetConf is the structure to configure one of the multiple targets for MultiServer.
type TargetConf struct {
	Destination  string // Destination URL or base
	MirrorOrigin bool   // whether to use the incoming request as URI and data params to outgoing one (proxy like)
	//	Return       bool   // Will return the result of this target
}

// MultiServerConfig configures the MultiServer and holds the HTTP client it uses for proxying.
type MultiServerConfig struct {
	Targets []TargetConf
	Serial  bool // Serialize or parallel queries
	//	Javascript bool // return data as UI suitable
	Name   string
	client *http.Client
}

func makeMirrorRequest(baseURL string, r *http.Request, data []byte) *http.Request {
	_ = "STUB: not implemented"
	return nil
}

// Copy all headers
// Host header is not in Header so safe to copy

// CopyHeaders copies all or trace headers from `r` into `req`.
func CopyHeaders(req, r *http.Request, all bool) {
	_ = "STUB: not implemented"
	// Copy only trace headers unless all is true.
	return
}

// explicitly disable User-Agent so it's not set
// to default value (go client lib 'feature' workaround)

// MakeSimpleRequest makes a new request for url but copies trace headers from input request r.
// or all the headers if copyAllHeaders is true.
func MakeSimpleRequest(url string, r *http.Request, copyAllHeaders bool) (*http.Request, *HTTPOptions) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Copy only trace headers or all of them:

// Add the headers from the form/query args "H" arguments: (only in trusted/copy all headers mode)

// force correct content length:

// TeeHandler common part between TeeSerialHandler and TeeParallelHandler.
func (mcfg *MultiServerConfig) TeeHandler(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func setupRequest(r *http.Request, i int, t TargetConf, data []byte) *http.Request {
	_ = "STUB: not implemented"
	return nil
}

// error already logged

// TeeSerialHandler handles teeing off traffic in serial (one at a time) mode.
func (mcfg *MultiServerConfig) TeeSerialHandler(w http.ResponseWriter, r *http.Request, data []byte) {
	_ = "STUB: not implemented"
	return
}

//nolint:gosec // the url is indeed user provided.

//nolint:gosec // the payload is indeed user provided.

func singleRequest(client *http.Client, w io.Writer, req *http.Request, statusPtr *int) {
	_ = "STUB: not implemented"
	return

	//nolint:gosec // the url is indeed user provided.
}

// TeeParallelHandler handles teeing off traffic in parallel (one goroutine each) mode.
func (mcfg *MultiServerConfig) TeeParallelHandler(w http.ResponseWriter, r *http.Request, data []byte) {
	_ = "STUB: not implemented"
	return
}

// Get overall status only ok if all OK, first non ok sets status

// Send all the data back to back

func setClientOptions(client *http.Client, opts *HTTPOptions) { _ = "STUB: not implemented"; return }

// TODO make configurable, should be fine for now for most but extreme -c values
// must be more than incoming parallelization; divided by number of fan out if using parallel mode

// This avoids Accept-Encoding: gzip being added to outgoing requests when no encoding accept is specified
// yet if passed by request, it will do gzip end to end. Issue #624.

// CreateProxyClient HTTP client for connection reuse.
func CreateProxyClient() *http.Client { _ = "STUB: not implemented"; return nil }

// MultiServer starts fan out HTTP server on the given port.
// Returns the mux and addr where the listening socket is bound.
// The port can be retrieved from it when requesting the 0 port as
// input for dynamic HTTP server.
func MultiServer(port string, cfg *MultiServerConfig) (*http.ServeMux, net.Addr) {
	_ = "STUB: not implemented"
	return nil, *new(net.Addr)
}

// port could be :0 for dynamic...

// error already logged

// get actual bound port in case of :0

// remove trailing / because we will concatenate the request URI
