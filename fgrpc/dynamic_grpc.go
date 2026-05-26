package fgrpc // import "fortio.org/fortio/fgrpc"

import (
	"context"

	"github.com/jhump/protoreflect/desc"    //nolint:staticcheck // TODO: migrate to v2 API
	"github.com/jhump/protoreflect/dynamic" //nolint:staticcheck // TODO: migrate to v2 API
	"google.golang.org/grpc"
)

// DynamicGrpcCall represents a prepared dynamic gRPC call with all necessary components.
type DynamicGrpcCall struct {
	MethodPath string           // e.g. "/Service/Method"
	RequestMsg *dynamic.Message // dynamic protobuf for request

	conn             *grpc.ClientConn       // gRPC connection to use for the call
	methodDescriptor *desc.MethodDescriptor // Method descriptor for the gRPC method
}

// parseFullMethod splits "Service/Method" or "/Service/Method" into service and method.
func parseFullMethod(full string) (string, string, error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

// dynamicGrpcCall performs a dynamic unary gRPC call.
func dynamicGrpcCall(ctx context.Context, call *DynamicGrpcCall) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// getMethodDescriptor retrieves the method descriptor for a given full method name.
func getMethodDescriptor(ctx context.Context, conn *grpc.ClientConn, fullMethod string) (*desc.MethodDescriptor, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// getRequestMessage creates a protobuf message from the JSON payload.
func getRequestMessage(md *desc.MethodDescriptor, jsonPayload string) (*dynamic.Message, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// return empty message if no payload
