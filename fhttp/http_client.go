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

import (
	"context"
	"crypto/tls"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/http/httptrace"
	"time"

	"fortio.org/fortio/stats"
)

// Fetcher is the URL content fetcher that the different client implements.
type Fetcher interface {
	// Fetch returns HTTP Status code, data, offset of body (for client which returns
	// headers)
	//
	// Deprecated: use StreamFetch with a DataWriter (nil if you don't need the data) instead.
	Fetch(ctx context.Context) (int, []byte, int)
	// StreamFetch returns HTTP Status code and body bytes read
	// (body is streamed to Dest writer or null), and header size for the fast client.
	StreamFetch(ctx context.Context) (int, int64, uint)
	// HasBuffer is true for the fast client and false for golang standard library based client.
	// it's used to know if calling Fetch() is actually better (fast client with headers to stderr)
	HasBuffer() bool
	// Close() cleans up connections and state - must be paired with NewClient calls.
	Close()
	// GetIPAddress() returns the occurrence of IP address used by this client connection,
	// and the connection time histogram (which includes the count).
	GetIPAddress() (*stats.Occurrence, *stats.Histogram)
}

const (
	uuidToken = "{uuid}"
)

var (
	// BufferSizeKb size of the buffer (max data) for optimized client in kilobytes defaults to 128k.
	BufferSizeKb = 128
	// CheckConnectionClosedHeader indicates whether to check for server side connection closed headers.
	CheckConnectionClosedHeader = false
	// 'constants', case doesn't matter for those 3.
	contentLengthHeader   = []byte("\r\ncontent-length:")
	connectionCloseHeader = []byte("\r\nconnection: close")
	chunkedHeader         = []byte("\r\nTransfer-Encoding: chunked")
	rander                = NewSyncReader(rand.New(rand.NewSource(time.Now().UnixNano()))) //nolint:gosec // we want fast not crypto
)

// NewHTTPOptions creates and initialize a HTTPOptions object.
// Do not change the URL directly later, make a new HTTPOptions.
// It replaces plain % to %25 in the url. If you already have properly
// escaped URLs use o.URL = to set it.
func NewHTTPOptions(url string) *HTTPOptions { _ = "STUB: not implemented"; return nil }

// Init initializes the headers in an HTTPOptions (User-Agent).
func (h *HTTPOptions) Init(url string) *HTTPOptions { _ = "STUB: not implemented"; return nil }

const (
	contentType   = "Content-Type"
	contentLength = "Content-Length"
)

// GenerateHeaders completes the header generation, including Content-Type/Length
// and user credential coming from the HTTP options in addition to extra headers
// coming from flags and AddAndValidateExtraHeader().
// Warning this gets called more than once, do not generate duplicate headers.
func (h *HTTPOptions) GenerateHeaders() http.Header {
	_ = "STUB: not implemented"
	return *
	// not already initialized from flags.
	new(http.Header)
}

// If content-type isn't already specified, and we have a payload, let's use the
// standard for binary content:

// Add content-length unless already set in custom headers (or we're not doing a POST)

// URLSchemeCheck makes sure the client will work with the scheme requested.
// it also adds missing http:// to emulate curl's behavior.
func (h *HTTPOptions) URLSchemeCheck() { _ = "STUB: not implemented"; return }

// longer of the 2 prefixes

// no need to tolower more than we check

// URL is good

const (
	retcodeOffset = int64(len("HTTP/1.X "))
	// HTTPReqTimeOutDefaultValue is the default timeout value. 3s.
	HTTPReqTimeOutDefaultValue = 3 * time.Second
)

// HTTPOptions holds the common options of both HTTP clients and the headers.
// Careful when adding fields that this gets shallow copied through DefaultHTTPOptions copies.
type HTTPOptions struct {
	TLSOptions
	URL               string
	NumConnections    int  // num connections (for std client)
	Compression       bool // defaults to no compression, only used by std client
	DisableFastClient bool // defaults to fast client
	HTTP10            bool // defaults to http1.1
	H2                bool // defaults to http1.1 (h2 only for stdclient)
	DisableKeepAlive  bool // so default is keep alive
	AllowHalfClose    bool // if not keepalive, whether to half close after request
	FollowRedirects   bool // For the Std Client only: follow redirects.
	initDone          bool
	https             bool   // whether URLSchemeCheck determined this was an https:// call or not
	Resolve           string // resolve Common Name to this IP when use CN as target URL
	// extraHeaders to be added to each request (UserAgent and headers set through AddAndValidateExtraHeader()).
	extraHeaders http.Header
	// Host is treated specially, remember that virtual header separately.
	hostOverride     string
	HTTPReqTimeOut   time.Duration // timeout value for HTTP request
	UserCredentials  string        // user credentials for authorization
	ContentType      string        // indicates request body type, implies POST instead of GET
	Payload          []byte        // body for HTTP request, implies POST if not empty.
	MethodOverride   string        // optional HTTP method override. Otherwise GET or POST when a payload or ContentType is set.
	LogErrors        bool          // whether to log non 2xx code as they occur or not
	ID               int           `json:"-"` // thread/connect id to use for logging (thread id when used as a runner)
	UniqueID         int64         `json:"-"` // Run identifier when used through a runner, copied from RunnerOptions.RunID
	SequentialWarmup bool          // whether to do http(s):// runs warmup sequentially or in parallel (new default is //)
	ConnReuseRange   [2]int        // range of max number of connection to reuse for each thread.
	// When false, re-resolve the DNS name when the connection breaks.
	NoResolveEachConn bool
	// Optional Offset Duration; to offset the histogram of the Connection duration
	Offset time.Duration
	// Optional resolution divider for the Connection duration histogram. In seconds. Defaults to 0.001 or 1 millisecond.
	Resolution float64
	// Optional ClientTrace factory to use if set. Only effective when using std client.
	ClientTrace CreateClientTrace `json:"-"`
	// Optional Transport chain factory to use if set. Only effective when using std client.
	// pass otelhttp.NewTransport for instance.
	Transport CreateTransport `json:"-"`
	// These following 2 options are only making sense for single operation (curl) mode.
	PayloadReader io.Reader `json:"-"` // if set, Payload is ignored and this is used instead.
	DataWriter    io.Writer `json:"-"` // if set, the response body is written to this writer.
}

// DefaultHTTPOptions is meant to be set by the main() from bincommon.SharedHTTPOptions() and used
// as a starting point for CommonHTTPOptionsFromForm which is used for FetchHandler and forwarder as
// well as the UI.
// Initialized to empty to avoid nil pointer deref in unit tests that do not call bincommon.SharedHTTPOptions().
var DefaultHTTPOptions = &HTTPOptions{}

type CreateClientTrace func(ctx context.Context) *httptrace.ClientTrace

type CreateTransport func(base http.RoundTripper) http.RoundTripper

// ResetHeaders resets all the headers, including the User-Agent: one (and the Host: logical special header).
// This is used from the UI as the user agent is settable from the form UI.
func (h *HTTPOptions) ResetHeaders() { _ = "STUB: not implemented"; return }

// InitHeaders initialize and/or resets the default headers (i.e., just User-Agent).
func (h *HTTPOptions) InitHeaders() { _ = "STUB: not implemented"; return }

// No other headers should be added here based on options content as this is called only once
// before command line option -H are parsed/set.

// PayloadUTF8 returns the payload as a string. If payload is null return empty string
// This is only needed due to gRPG ping proto. It takes string instead of byte array.
func (h *HTTPOptions) PayloadUTF8() string { _ = "STUB: not implemented"; return "" }

// gRPC doesn't like invalid utf-8 strings, get rid of them

// but then keep the expected bytes length (though it'll compressed unlike the original)

// ValidateAndAddBasicAuthentication validates user credentials and adds basic authentication to HTTP header,
// if user credentials are valid.
func (h *HTTPOptions) ValidateAndAddBasicAuthentication(headers http.Header) error {
	_ = "STUB: not implemented"
	return nil
}

// user credential is not entered

// AllHeaders returns the current set of headers including virtual/special Host header.
func (h *HTTPOptions) AllHeaders() http.Header { _ = "STUB: not implemented"; return *new(http.Header) }

// Method returns the method of the HTTP req.
func (h *HTTPOptions) Method() string { _ = "STUB: not implemented"; return "" }

// AddAndValidateExtraHeader collects extra headers (see commonflags.go for example).
func (h *HTTPOptions) AddAndValidateExtraHeader(hdr string) error {
	_ = "STUB: not implemented"
	// This function can be called from the flag settings, before we have a URL
	// so we can't just call h.Init(h.URL)
	return nil
}

// No TrimSpace for the value, so we can set empty "" vs. just whitespace " " which
// will get trimmed later but treated differently: not emitted vs. emitted empty for User-Agent.

// 2 headers need trimmed to not have extra spaces:

// This one needs to be trimmed

func (h *HTTPOptions) ValidateAndSetConnectionReuseRange(inp string) error {
	_ = "STUB: not implemented"
	return nil
}

// newHttpRequest makes a new HTTP GET request for URL with User-Agent.
func newHTTPRequest(o *HTTPOptions) (*http.Request, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//nolint:noctx,gosec // we pass context later in Run()/Fetch(); and yes the url is input.

//nolint:nestif // not that bad but maybe should be fixed.
// Additional validation for the URL so we abort early on fatal errors even for the std client.
// fixes #784

// Another workaround for std client otherwise trying to set a default User-Agent

// Client object for making repeated requests of the same URL using the same
// HTTP client (net/http).
// TODO: refactor common parts with FastClient.
type Client struct {
	url                  string
	path                 string // original path of the request's url
	rawQuery             string // original query params
	body                 []byte // original body of the request
	req                  *http.Request
	client               *http.Client
	transport            Transport
	pathContainsUUID     bool // if URL contains the "{uuid}" pattern (lowercase)
	rawQueryContainsUUID bool // if any query params contains the "{uuid}" pattern (lowercase)
	bodyContainsUUID     bool // if body contains the "{uuid}" pattern (lowercase)
	logErrors            bool
	id                   int
	runID                int64
	ipAddrUsage          *stats.Occurrence
	connectStats         *stats.Histogram
	clientTrace          CreateClientTrace
	dataWriter           io.Writer
}

func (c *Client) HasBuffer() bool {
	_ = "STUB: not implemented"

	// Close cleans up any resources used by NewStdClient.
	return false
}

func (c *Client) Close() { _ = "STUB: not implemented"; return }

// ChangeURL only for standard client, allows fetching a different URL.
func (c *Client) ChangeURL(urlStr string) (err error) { _ = "STUB: not implemented"; return nil }

// Fetch is the backward compatible version of StreamFetch to avoid
// rewriting a bunch of tests but should not be used for load tests
// (where we don't care about the data and only the stats)
// Use StreamFetch instead.
func (c *Client) Fetch(ctx context.Context) (int, []byte, int) {
	_ = "STUB: not implemented"
	return 0, nil, 0
}

// StreamFetch fetches the byte and code for pre-created std client.
// header length (3rd returned value) is always 0 for that client
// and only available with the fastclient.
func (c *Client) StreamFetch(ctx context.Context) (int, int64, uint) {
	_ = "STUB: not implemented"
	// req can't be null (client itself would be null in that case)
	return 0, 0, 0
}

//nolint:gosec // the url is indeed user provided.

// GetIPAddress get the IP address that DNS resolves to when using stdClient and connection stats.
func (c *Client) GetIPAddress() (*stats.Occurrence, *stats.Histogram) {
	_ = "STUB: not implemented"
	return nil, nil
}

// NewClient creates either a standard or fast client (depending on
// the DisableFastClient flag).
func NewClient(o *HTTPOptions) (Fetcher, error) {
	_ = "STUB: not implemented"
	// For completely new options
	return *new(Fetcher), nil
}

// Transport common interface between http.Transport and http2.Transport.
type Transport interface {
	http.RoundTripper
	CloseIdleConnections()
}

// NewStdClient creates a client object that wraps the net/http standard client.
func NewStdClient(o *HTTPOptions) (*Client, error) {
	_ = "STUB: not implemented"
	// also normalizes NumConnections etc to be valid.
	return nil, nil
}

// Keep track of timing for connection (re)establishment.

// redirect all connections to resolved IP, and use Common Name (CN) as Server Name Indication (SNI) host

// No change when it wasn't set before (first time) and when the value isn't actually changing either.

// internal transport, unwrapped (to close idle conns)

// Need to do h2c instead of normal transport
// Note: this likely means connection multiplexing / not sure how to force unique connections
// with http2.Transport.

// Lets us see the raw response instead of auto following redirects.

// FetchURL fetches the data at the given URL using the standard client and default options.
// Returns the HTTP status code (http.StatusOK == 200 for success) and the data.
// To be used only for single fetches or when performance doesn't matter as the client is closed at the end.
//
// Deprecated: use StreamURL instead.
func FetchURL(url string) (int, []byte) { _ = "STUB: not implemented"; return 0, nil }

func StreamURL(url string, w io.Writer) int { _ = "STUB: not implemented"; return 0 }

// Maximize chances of getting the data back, vs the raw payload like the fast client

// Fetch creates a client an performs a fetch according to the HTTP options passed in.
// To be used only for single fetches or when performance doesn't matter as the client is closed at the end.
//
// Deprecated: use StreamFetch instead.
func Fetch(httpOptions *HTTPOptions) (int, []byte) { _ = "STUB: not implemented"; return 0, nil }

// StreamFetch creates a client an performs a fetch according to the HTTP options passed in.
// To be used only for single fetches or when performance doesn't matter as the client is closed at the end.
func StreamFetch(httpOptions *HTTPOptions) int { _ = "STUB: not implemented"; return 0 }

// FastClient is a fast, lockfree single purpose HTTP 1.0/1.1 client.
type FastClient struct {
	buffer       []byte
	req          []byte
	dest         net.Addr
	socket       net.Conn
	reader       *DelayedErrorReader
	socketCount  int // number of sockets attempts, same as the new connectStats.Count() + DNS errors if any.
	size         int64
	code         int
	errorCount   int
	headerLen    uint
	url          string
	host         string
	hostname     string
	port         string
	http10       bool // HTTP 1.0, simplest: no Host, forced no keepAlive, no parsing
	keepAlive    bool
	parseHeaders bool // don't bother in http/1.0
	halfClose    bool // allow/do half close when keepAlive is false
	reqTimeout   time.Duration
	uuidMarkers  [][]byte
	logErrors    bool
	id           int
	runID        int64
	https        bool
	tlsConfig    *tls.Config
	// Resolve the DNS name for each connection
	resolve           string
	noResolveEachConn bool
	ipAddrUsage       *stats.Occurrence
	// range of connection reuse threshold that current thread will choose from
	connReuseRange [2]int
	connReuse      int
	reuseCount     int
	connectStats   *stats.Histogram
	dataWriter     io.Writer
}

// GetIPAddress get ip address that DNS resolved to when using fast client and connection stats.
func (c *FastClient) GetIPAddress() (*stats.Occurrence, *stats.Histogram) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *FastClient) HasBuffer() bool {
	_ = "STUB: not implemented"

	// Close cleans up any resources used by FastClient.
	return false
}

func (c *FastClient) Close() { _ = "STUB: not implemented"; return }

// NewFastClient makes a basic, efficient HTTP 1.0/1.1 client.
// This function itself doesn't need to be super efficient as it is created at
// the beginning and then reused many times.
func NewFastClient(o *HTTPOptions) (Fetcher, error) {
	_ = "STUB: not implemented" //nolint:funlen // yes it's long.
	return *new(Fetcher), nil
}

// Parse the url, extract components.

// Randomly assign a max connection reuse threshold to this thread.

// note: Host includes the port

// Keep track of timing for connection (re)establishment.

// ie HTTP which turns into 80 later

// strangely we get a non nil wrap of nil if assigning to addr directly

// Error already logged

// Create the bytes for the request:

// Shouldn't have a port #571

// Rest of normal HTTP 1.1 processing:

// This writes multiple valued headers properly (unlike calling Get() to do it ourselves)

// Add the payload to HTTP body

// return the result from the state.
func (c *FastClient) returnRes() (int, int64, uint) { _ = "STUB: not implemented"; return 0, 0, 0 }

// connect to destination.
func (c *FastClient) connect(ctx context.Context) (net.Conn, *DelayedErrorReader) {
	_ = "STUB: not implemented"
	return *new(net.Conn), nil
}

// Resolve the DNS name when making new connections.

// Extra error codes outside of the HTTP Status code ranges. ie negative.
const (
	// SocketError is return when a transport error occurred: unexpected EOF, connection error, etc...
	SocketError = -1
	// RetryOnce is used internally as an error code to allow 1 retry for bad socket reuse.
	RetryOnce = -2
)

// Fetch fetches the URL content. Returns HTTP code, data, offset of body.
func (c *FastClient) Fetch(ctx context.Context) (int, []byte, int) {
	_ = "STUB: not implemented"
	// We don't want to even use a writer as the buffer is there and fixed
	// so we keep that path optimized.
	return 0, nil, 0
}

// we're inlining the old returnRes() below so no need to capture the return values

// StreamFetch fetches the URL content. Returns HTTP code, data written to the writer, length of headers.
func (c *FastClient) StreamFetch(ctx context.Context) (int, int64, uint) {
	_ = "STUB: not implemented"
	return 0, 0, 0
}

// Connect or reuse existing socket:

// because of error returns and single retry

// Send the request:

// it's ok for the (idle) socket to die once, auto reconnect:

// recurse once

//nolint:nestif // not that bad.

// else:

// Read the response:

// Special "eof on reused socket" code
// recurse once

// Return the result:

func codeIsOK(code int) bool {
	_ = "STUB: not implemented"
	// TODO: make this configurable
	return false
}

// DelayedErrorReader is a reader that never returns an error along with a non 0 read.
// It will return the error on the next read. In other words n > 0 is always ok and
// n is always 0 if there is an error. This is useful to simplify code and deal
// with readers that can return both an error and data (like go 1.23+ TLS conn.Read).
type DelayedErrorReader struct {
	r   io.Reader
	err error
}

func (d *DelayedErrorReader) Read(p []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (d *DelayedErrorReader) Close() error { _ = "STUB: not implemented"; return nil }

// Response reading:
//
//nolint:nestif,funlen,gocognit,gocyclo,maintidx // TODO: refactor - unwiedly/ugly atm.
func (c *FastClient) readResponse(conn *DelayedErrorReader, socket net.Conn, reusedSocket bool) {
	_ = "STUB: not implemented"
	return
}

// TODO: safer to start with -1 / SocketError and fix ok for HTTP/1.0
// In HTTP/1.0 mode we don't bother parsing anything

// Ugly way to cover the case where we get more than 1 chunk at the end
// TODO: need automated tests

// Ok for reused socket to be dead once (close by server)

// close the previous one

// special "retry once" code

// handled below as possibly normal end of stream after we read something

// Have not yet parsed the headers, need to parse the headers, and have enough data to
// at least parse the HTTP status code returned:

// even if the bytes are garbage we'll get a non 200 code (bytes are unsigned)
// TODO do that only once...
// TODO handle 100 Continue, make the "ok" codes configurable

// TODO: keep track of list of newlines to efficiently search headers only there

// found end of headers

// start there next read

// We have headers !
// we use this and not endofHeadersStart so http/1.0 does return 0 and not the optimization for search start

// Find the content length or chunked mode

// Content-Length mode:

// somehow without the if we spend 400ms/10s in LogV (!)

// Chunked mode (or err/missing):

// chunk length not available yet

// extra CR LF

// can't keep keepAlive

// end of content-length section

// TODO: just consume the extra instead
// or rather use the dataWriter post headers

// reset to read as much as available

// end of big if parse header

// Next chunk:

// extra CR LF

// we're done!

// end of big for loop
// Figure out whether to keep or close the socket:

// keep the open socket

// we cleared c.socket in caller already

// Check if current thread reached the connection reuse threshold.
func (c *FastClient) reachedReuseThreshold() bool { _ = "STUB: not implemented"; return false }

func generateUUID() string {
	_ = "STUB: not implemented"
	// We use math random instead of crypto random generator due to performance.
	return ""
}

// Generate reuse threshold based on the min and max value in the flag.
func generateReuseThreshold(minV int, maxV int) int { _ = "STUB: not implemented"; return 0 }

//nolint:gosec // we want fast not crypto

// Resolve the DNS hostname to ip address or assign the override IP.
func resolve(ctx context.Context, hostname string, port string,
	overrideIP string, ipAddrUsage *stats.Occurrence,
) (*net.TCPAddr, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
