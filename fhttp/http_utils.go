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
	"compress/gzip"
	"crypto/tls"
	"io"
	"net/http"
	"sync"
	"time"

	"fortio.org/dflag"
	"fortio.org/duration"
	"fortio.org/log"
)

// TLSOptions are common TLS related options between https and grpc.
type TLSOptions struct {
	Insecure         bool   // Do not verify certs
	MTLS             bool   // Use mutual TLS, require client cert
	CACert           string // `Path` to a custom CA certificate file to be used
	Cert             string // `Path` to the certificate file to be used
	Key              string // `Path` to the key file used
	UnixDomainSocket string // `Path` of Unix domain socket to use instead of host:port
}

func (to *TLSOptions) DoTLS() bool { _ = "STUB: not implemented"; return false }

// TLSConfig creates a tls.Config based on input TLSOptions.
// For https, ServerName is set later (once host is determined after URL parsing
// and depending on hostOverride). Used for both client and server TLS config.
func (to *TLSOptions) TLSConfig() (*tls.Config, error) { _ = "STUB: not implemented"; return nil, nil }

// Load CA cert

// Used for the fast case insensitive search.
const toUpperMask = ^byte('a' - 'A')

// Slow but correct version.
func toUpper(b byte) byte { _ = "STUB: not implemented"; return 0 }

// ASCIIToUpper returns a byte array equal to the input string but in lowercase.
// Only works for ASCII, not meant for Unicode.
func ASCIIToUpper(str string) []byte { _ = "STUB: not implemented"; return nil }

// less surprising if we only mangle the extended characters

// Attention: _ here != i for Unicode characters
//nolint:gosec // not meant for unicode indeed as documented.

// FoldFind searches the bytes assuming ASCII, ignoring the lowercase bit
// for testing. Not intended to work with Unicode, meant for HTTP headers
// and to be fast (see benchmark in test file).
func FoldFind(haystack []byte, needle []byte) (bool, int) {
	_ = "STUB: not implemented"
	return false, 0
}

// those 2 ifs also handles haystackLen == 0

// This line is quite performance sensitive. calling toUpper() for instance
// is a 30% hit, even if called only on the haystack. The XOR lets us be
// true for equality and the & with mask also true if the only difference
// between the 2 is the case bit.
// == 0 if strictly equal

// does ++ most of the time

// ParseDecimal extracts the first positive integer number from the input.
// spaces are ignored.
// any character that isn't a digit cause the parsing to stop.
func ParseDecimal(inp []byte) int64 { _ = "STUB: not implemented"; return 0 }

// ParseChunkSize extracts the chunk size and consumes the line.
// Returns the offset of the data and the size of the chunk,
// 0, -1 when not found.
func ParseChunkSize(inp []byte) (int64, int64) { _ = "STUB: not implemented"; return 0, 0 }

//nolint:nestif // should/could be refactored.

// After digits, skipping ahead to find \r\n

// good case

// DebugSummary returns a string with the size and escaped first max/2 and
// last max/2 bytes of a buffer (or the whole escaped buffer if small enough).
func DebugSummary(buf []byte, maxV int) string {
	_ = "STUB: not implemented"
	// moved to fnet package
	return ""
}

// -- server utils

func removeTrailingPercent(s string) string { _ = "STUB: not implemented"; return "" }

// generateStatus from string, format: status="503" for 100% 503s
// status="503:20,404:10,403:0.5" for 20% 503s, 10% 404s, 0.5% 403s 69.5% 200s.
func generateStatus(status string) int { _ = "STUB: not implemented"; return 0 }

// Simple non probabilistic status case:

// Round() needed to cover 'exactly' 100% and not more or less because of rounding errors

//nolint:gosec // we want fast not crypto

// default/reminder of probability table

// generateSize from string, format: "size=512" for 100% 512 bytes body replies,
// size="512:20,16384:10" for 20% 512 bytes, 10% 16k, 70% default echo back.
// returns -1 for the default case, so one can specify 0 and force no payload
// even if it's a post request with a payload (to test asymmetric large inbound
// small outbound).
// TODO: refactor similarities with status and delay.
func generateSize(sizeInput string) (size int) {
	_ = "STUB: not implemented"
	// default value/behavior
	return 0
}

// Simple non probabilistic status case:

// Round() needed to cover 'exactly' 100% and not more or less because of rounding errors

//nolint:gosec // we want fast not crypto

// default/reminder of probability table

// MaxDelay is the maximum delay allowed for the echoserver responses.
// It is a dynamic flag with default value of 1.5s so we can test the default 1s timeout in envoy.
var MaxDelay = dflag.New(1500*time.Millisecond,
	"Maximum sleep time for delay= echo server parameter. dynamic flag.")

// generateDelay from string, format: delay="100ms" for 100% 100ms delay
// delay="10ms:20,20ms:10,1s:0.5" for 20% 10ms, 10% 20ms, 0.5% 1s and 69.5% 0
// TODO: very similar with generateStatus - refactor?
func generateDelay(delay string) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// Simple non probabilistic status case:

// Round() needed to cover 'exactly' 100% and not more or less because of rounding errors

//nolint:gosec // we want fast not crypto

// generateSingleProbability takes a string value and a name and returns a boolean.
// false if the value is missing or "false".
// true if the value is "true" or doesn't parse as a floating point number.
// otherwise if the value is a floating point number X; use it as a percentage
// and roll a dice to be true X% of the time.
func generateSingleProbability(value string, name string) bool {
	_ = "STUB: not implemented"
	return false
}

// avoid throwing error for pre 1.22 syntax

//nolint:gosec // we want fast not crypto

// generateClose from string, format: close=true for 100% close
// close=true:10 or close=10 for 10% socket close.
func generateClose(closeStr string) bool { _ = "STUB: not implemented"; return false }

// generateGzip from string, format: gzip=true or gzip=100 for 100% gzip
// gzip=42.3 for 42.3% gzip result (if Accept-Encoding is gzip).
func generateGzip(gzipStr string) bool { _ = "STUB: not implemented"; return false }

// RoundDuration rounds to 10th of second. Returned type is [fortio.org/duration.Duration]
// which has a String() version returning weeks and days (eg 2w3d21h30m45.3s) thus making
// more readable for long durations (like the server uptime).
func RoundDuration(d time.Duration) duration.Duration {
	_ = "STUB: not implemented"
	return *new(duration.Duration)
}

// Inspired by https://gist.github.com/CJEnright/bc2d8b8dc0c1389a9feeddb110f822d7 (thanks!)
// (with fixes/adaptation)

var gzPool = sync.Pool{
	New: func() any {
		log.LogVf("Pool new gzip")
		w := gzip.NewWriter(io.Discard)
		return w
	},
}

// GzipResponseWriter wraps the response and gzips the content.
type GzipResponseWriter struct {
	io.Writer
	http.ResponseWriter
	gz *gzip.Writer
}

// WriteHeader intercepts the actual to remove any Content-Length that may have been added before compression.
func (w *GzipResponseWriter) WriteHeader(status int) { _ = "STUB: not implemented"; return }

// Write sends the Write() to the gzip Writer.
func (w *GzipResponseWriter) Write(b []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0,

		// Close must be called in defer inside the handler using this.
		nil
}

func (w *GzipResponseWriter) Close() error { _ = "STUB: not implemented"; return nil }

// just in case there is a bug, will be NPE instead of race

// Flush so this is a flusher.
func (w *GzipResponseWriter) Flush() { _ = "STUB: not implemented"; return }

// NewGzipHTTPResponseWriter returns a wrapper for gzip'ing the response.
func NewGzipHTTPResponseWriter(w http.ResponseWriter) *GzipResponseWriter {
	_ = "STUB: not implemented"
	return nil
}

// Gzip wraps a handler for automatic gzip.
func Gzip(next http.Handler) http.Handler { _ = "STUB: not implemented"; return *new(http.Handler) }

// in our case we only wrap if we decided (gzip=x % rolled true) to gzip and so we already checked headers
// but leaving the check so this can be reused in generic code.

// -- formerly in uihandler:

// HTMLEscapeWriter is an io.Writer escaping the output for safe HTML inclusion.
type HTMLEscapeWriter struct {
	NextWriter io.Writer
	Flusher    http.Flusher
}

func (w *HTMLEscapeWriter) Write(p []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

// NewHTMLEscapeWriter creates a io.Writer that can safely output
// to an http.ResponseWrite with HTMLEscape-ing.
func NewHTMLEscapeWriter(w io.Writer) io.Writer { _ = "STUB: not implemented"; return *new(io.Writer) }

// OnBehalfOf adds a header with the remote addr to an http options object.
func OnBehalfOf(o *HTTPOptions, r *http.Request) { _ = "STUB: not implemented"; return }

// OnBehalfOfRequest same as OnBehalfOf but places the header directly on the dst request object
// but also adds a X-Proxy-Agent header if the user-agent isn't already the same as this running
// server's version.
func OnBehalfOfRequest(to *http.Request, from *http.Request) { _ = "STUB: not implemented"; return }

// AddHTTPS replaces http:// in url with https:// or prepends https:///
// if url does not contain the http:// prefix.
func AddHTTPS(url string) string { _ = "STUB: not implemented"; return "" }

// returns url with normalized lowercase https prefix

// url must not contain any prefix, so add https prefix

// generateBase64UserCredentials encodes the user credential to base64 and adds a Basic as prefix.
func generateBase64UserCredentials(userCredentials string) string {
	_ = "STUB: not implemented"
	return ""
}

// SyncReader is a thread-safe wrapper for a reader.
type SyncReader struct {
	lk     sync.Mutex
	reader io.Reader
}

// NewSyncReader returns a new thread-safe reader.
func NewSyncReader(reader io.Reader) *SyncReader { _ = "STUB: not implemented"; return nil }

func (r *SyncReader) Read(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

// CommonHTTPOptionsFromForm is used essentially in ui/uihandler.go but we want to reuse some options
// for fetching URLs too. Also ideally would get refactored to work for rapi/.
func CommonHTTPOptionsFromForm(r *http.Request) *HTTPOptions { _ = "STUB: not implemented"; return nil }

// will be 0 if empty, which is handled by runner and opts

// to be normalized in init 0 replaced by default value only in HTTP runner, not here as this could be a TCP or UDP runner
// fixes #651 - i.e., don't normalize here
