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

package fhttp // import "fortio.org/fortio/fhttp"

// pprof import to get /debug/pprof endpoints on a mux through SetupPPROF.

import (
	"net"
	"net/http"
	"sync"
	"time"

	"fortio.org/dflag"
)

// -- Echo Server --

var (
	// Start time of the server (used in debug handler for uptime).
	startTime = time.Now()
	// EchoRequests is the number of request received. Only updated in Debug mode.
	EchoRequests            int64
	DefaultEchoServerParams = dflag.New("",
		"Default parameters/querystring to use if there isn't one provided explicitly. E.g \"status=404&delay=3s\"")
	Fetch2CopiesAllHeader = dflag.NewBool(true,
		"Determines if only tracing or all headers (and cookies) are copied from request on the fetch2 ui/server endpoint")
	ServerIdleTimeout = dflag.New(30*time.Second, "Default IdleTimeout for servers")
)

func Flush(w http.ResponseWriter) { _ = "STUB: not implemented"; return }

type FlushWriter struct {
	w http.ResponseWriter
}

func (fw FlushWriter) Write(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

// QueryArg(r,...) is like r.FormValue(...) but exclusively
// getting the values from the query string (as we use the body for data).
// Result of parsing the query string is cached in r.Form so we don't keep
// parsing it and so r.Form can be used for multivalued entries like r.Form["header"].
func QueryArg(r *http.Request, key string) string { _ = "STUB: not implemented"; return "" }

// EchoHandler is an HTTP server handler echoing back the input.
func EchoHandler(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	// EchoHandler is an HTTP server handler echoing back the input.
	return
}

func echoHandler(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// -1 means no size/payload mode

// Also read the whole input if we're supposed to write something unrelated like size=100

// echo back the Content-Type and Content-Length in the response

// h2 non gzip, non size case: stream the body back

// handleCommonArgs common flags for debug and echo handlers from query string only.
func handleCommonArgs(w http.ResponseWriter, r *http.Request) (rqNum int64) {
	_ = "STUB: not implemented"
	return 0
}

// Note this easily lead to contention, debug mode only (or low qps).

// process header(s) args, must be before size to compose properly

// rqNum ie 0 most of the time

func writePayload(w http.ResponseWriter, status int, size int) { _ = "STUB: not implemented"; return }

func closingServer(listener net.Listener) error { _ = "STUB: not implemented"; return nil }

// HTTPServer creates an HTTP server named name on address/port.
// Port can include binding address and/or be port 0.
func HTTPServer(name string, port string) (*http.ServeMux, net.Addr) {
	_ = "STUB: not implemented"
	return nil, *new(net.Addr)
}

// HTTPServerWithHandler creates and h2c compatible server named name on address/port.
// Port can include binding address and/or be port 0.
// Takes in a handler.
func HTTPServerWithHandler(name string, port string, hdlr http.Handler) net.Addr {
	_ = "STUB: not implemented"
	return *new(net.Addr)
}

// error already logged

func HTTPSServer(name string, port string, to *TLSOptions) (*http.ServeMux, net.Addr) {
	_ = "STUB: not implemented"
	return nil, *new(net.Addr)
}

// error already logged

// DynamicHTTPServer listens on an available port, sets up an HTTP or a closing
// server simulating an HTTPS server (when closing is true) server on it and
// returns the listening port and mux to which one can attach handlers to.
// Note: in a future version of istio, the closing will be actually be secure
// on/off and create an HTTPS server instead of a closing server.
// As this is a dynamic TCP socket server, the address is TCP.
func DynamicHTTPServer(closing bool) (*http.ServeMux, *net.TCPAddr) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Note: we actually use the fact it's not supported as an error server for tests - need to change that

/*
// DebugHandlerTemplate returns debug/useful info on the HTTP request.
// slower heavier but nicer source code version of DebugHandler
func DebugHandlerTemplate(w http.ResponseWriter, r *http.Request) {
	log.LogVf("%v %v %v %v", r.Method, r.URL, r.Proto, r.RemoteAddr)
	hostname, _ := os.Hostname()
	data, err := io.ReadAll(r.Body)
	if err != nil {
		log.Errf("Error reading %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// Note: this looks nicer but is about 2x slower / less qps / more cpu and 25% bigger executable than doing the writes oneself:
	const templ = `Φορτίο version {{.Version}} echo debug server on {{.Hostname}} - request from {{.R.RemoteAddr}}

{{.R.Method}} {{.R.URL}} {{.R.Proto}}

headers:

{{ range $name, $vals := .R.Header }}{{range $val := $vals}}{{$name}}: {{ $val }}
{{end}}{{end}}
body:

{{.Body}}
{{if .DumpEnv}}
environment:
{{ range $idx, $e := .Env }}
{{$e}}{{end}}
{{end}}`
	t := template.Must(template.New("debugOutput").Parse(templ))
	err = t.Execute(w, &struct {
		R        *http.Request
		Hostname string
		Version  string
		Body     string
		DumpEnv  bool
		Env      []string
	}{r, hostname, Version, DebugSummary(data, 512), QueryArg(r,"env") == "dump", os.Environ()})
	if err != nil {
		Critf("Template execution failed: %v", err)
	}
	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
}
*/

// DebugHandler returns debug/useful info to HTTP client.
// Note this can be dangerous and shouldn't be exposed to the internet.
// A safer version is available as part of fortio's proxy
// https://github.com/fortio/proxy/blob/main/rp/reverse_proxy.go
func DebugHandler(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// Host is removed from headers map and put here (!)

/*
	expected := r.ContentLength
	if expected < 0 {
		expected = 0 // GET have -1 content length
	}
	dataBuffer := make([]byte, expected)
	numRead, err := r.Body.Read(dataBuffer)
	log.LogVf("read %d/%d: %v", numRead, expected, err)
	data := dataBuffer[0:numRead]
	if err != nil && !errors.Is(err, io.EOF) {
*/

// Flush(w)

// CacheOn sets the header for indefinite caching.
func CacheOn(w http.ResponseWriter) { _ = "STUB: not implemented"; return }

// EchoDebugPath returns the additional echo handler path behind debugPath (ie /debug -> /debug/echo/).
func EchoDebugPath(debugPath string) string { _ = "STUB: not implemented"; return "" }

// Serve starts a debug / echo HTTP server on the given port.
// Returns the mux and addr where the listening socket is bound.
// The .Port can be retrieved from it when requesting the 0 port as
// input for dynamic HTTP server.
func Serve(port, debugPath string) (*http.ServeMux, net.Addr) {
	_ = "STUB: not implemented"
	return nil, *new(net.Addr)
}

// ServeTLS starts a debug / echo server on the given port,
// using TLS if certPath and keyPath aren't empty.
func ServeTLS(port, debugPath string, to *TLSOptions) (*http.ServeMux, net.Addr) {
	_ = "STUB: not implemented"
	return nil, *new(net.Addr)
}

// error already logged

// Fix #524

// ServeTCP is Serve() but restricted to TCP (return address is assumed
// to be TCP - will panic for Unix domain).
func ServeTCP(port, debugPath string) (*http.ServeMux, *net.TCPAddr) {
	_ = "STUB: not implemented"
	return nil, nil
}

// error already logged

// -- formerly in ui handler

// SetupPPROF add pprof to the mux (mirror the init() of HTTP pprof).
func SetupPPROF(mux *http.ServeMux) { _ = "STUB: not implemented"; return }

// -- Fetch er (simple HTTP proxy) --

var (
	sharedProxyClient *http.Client
	once              sync.Once
)

func getProxyClient() *http.Client { _ = "STUB: not implemented"; return nil }

// FetcherHandler2 is the handler for the fetcher/proxy that supports h2 input and makes a
// new request with all headers copied (allows to test sticky routing)
// Note this should only be made available to trusted clients.
func FetcherHandler2(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

//nolint:gosec // the url is indeed config provided.

// FetcherHandler is the handler for the fetcher/proxy.
func FetcherHandler(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// Don't forget to close the connection:

// Stripped prefix gets replaced by ./ - sometimes...

//nolint:contextcheck // TODO: yes we should plug an aborter in the HTTP options that's based on this request's context.

// error logged already

// -- Redirection to https feature --

// RedirectToHTTPSHandler handler sends a redirect to same URL with https.
func RedirectToHTTPSHandler(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

// RedirectToHTTPS Sets up a redirector to https on the given port.
// (Do not create a loop, make sure this is addressed from an ingress).
func RedirectToHTTPS(port string) net.Addr { _ = "STUB: not implemented"; return *new(net.Addr) }

// Deprecated: use fortio.org/log.LogAndCall().
func LogAndCall(msg string, hf http.HandlerFunc) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}

// LogAndCallNoArg is LogAndCall for functions not needing the response/request args.
// Short cut for:
//
//	log.LogAndCall(msg, func(_ http.ResponseWriter, _ *http.Request) { f() })
func LogAndCallNoArg(msg string, f func()) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}
