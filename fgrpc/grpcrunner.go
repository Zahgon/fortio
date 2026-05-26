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

package fgrpc // import "fortio.org/fortio/fgrpc"

import (
	"context"
	"time"

	"fortio.org/fortio/fhttp"
	"fortio.org/fortio/periodic" //nolint:staticcheck // TODO: migrate to v2 API

	//nolint:staticcheck // TODO: migrate to v2 API
	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
)

// Dial dials gRPC using insecure or TLS transport security when serverAddr
// has prefixHTTPS or cert is provided. If override is set to a non-empty string,
// it will override the virtual host name of authority in requests.
func Dial(o *GRPCRunnerOptions) (*grpc.ClientConn, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//nolint:staticcheck // NewClient() makes the tests fail, not sure why

// TODO: refactor common parts between HTTP and gRPC runners.

// GRPCRunnerResults is the aggregated result of an GRPCRunner.
// Also is the internal type used per thread/goroutine.
type GRPCRunnerResults struct {
	periodic.RunnerResults
	clientH     grpc_health_v1.HealthClient
	reqH        grpc_health_v1.HealthCheckRequest
	clientP     PingServerClient
	reqP        PingMessage
	RetCodes    HealthResultMap
	Destination string
	Streams     int
	Ping        bool
	Metadata    metadata.MD
	dynamicCall *DynamicGrpcCall
}

// Run exercises GRPC health check or ping at the target QPS.
// To be set as the Function in RunnerOptions.
func (grpcstate *GRPCRunnerResults) Run(outCtx context.Context, t periodic.ThreadID) (bool, string) {
	_ = "STUB: not implemented"
	return false, ""
}

// filtered one

// GRPCRunnerOptions includes the base RunnerOptions plus gRPC specific
// options.
type GRPCRunnerOptions struct {
	periodic.RunnerOptions
	fhttp.TLSOptions
	Destination        string
	Service            string            // Service to be checked when using gRPC health check
	Profiler           string            // file to save profiles to. defaults to no profiling
	Payload            string            // Payload to be sent for gRPC ping service
	Streams            int               // number of streams. total go routines and data streams will be streams*numthreads.
	Delay              time.Duration     // Delay to be sent when using gRPC ping service
	CertOverride       string            // Override the cert virtual host of authority for testing
	AllowInitialErrors bool              // whether initial errors don't cause an abort
	UsePing            bool              // use our own Ping proto for gRPC load instead of standard health check one.
	Metadata           metadata.MD       // input metadata that will be added to the request
	dialOptions        []grpc.DialOption // gRPC dial options extracted from Metadata (authority and user-agent extracted)
	filteredMetadata   metadata.MD       // filtered version of Metadata metadata (without authority and user-agent)
	GrpcCompression    bool              // enable gRPC compression
	GrpcMethod         string            // gRPC method to call (Service/Method)
}

// RunGRPCTest runs an HTTP test and returns the aggregated stats.
//
//nolint:funlen, gocognit, gocyclo, maintidx // yes it's long.
func RunGRPCTest(o *GRPCRunnerOptions) (*GRPCRunnerResults, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// sort of todo, this redoing some of periodic normalize (but we can't use normalize which does too much)

// may change

// the original one

// Important as the default value is set from nil to stdout inside NewPeriodicRunner

// the one used to send

// TODO: support parallel warmup(implemented in http)

// Use reflection to get method descriptor and create request message, if not already done.
// these can be reused across threads

// Setup the stats for each 'thread'

// get up-to-date statistics

// Numthreads may have reduced

// Q: is there some copying each time stats[i] is used?

// TODO: if gRPC client needs 'cleanup'/Close like HTTP one, do it on original NumThreads

// Cleanup state:

// grpcDestination parses dest and returns dest:port based on dest being
// a hostname, IP address, hostname:port, or ip:port. The original dest is
// returned if dest is an invalid hostname or invalid IP address. An http/https
// prefix is removed from dest if one exists and the port number is set to
// StandardHTTPPort for http, StandardHTTPSPort for https, or DefaultGRPCPort
// if http, https, or :port is not specified in dest.
// TODO: change/fix this (NormalizePort and more).
func grpcDestination(dest string) (parsedDest string) {
	_ = "STUB: not implemented"

	// strip any unintentional http/https scheme prefixes from dest
	// and set the port number.
	return ""
}

// parsedDest is in the form of a domain name,
// append ":port" and return.

// extractDialOptionsAndFilter converts special MD into dial options and filters them in outMD.
func extractDialOptionsAndFilter(in metadata.MD) (out []grpc.DialOption, outMD metadata.MD) {
	_ = "STUB: not implemented"
	return nil, *new(metadata.MD)
}

// Transfer these 2
