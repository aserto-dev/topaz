package v3

import (
	"context"

	dsr "github.com/aserto-dev/topaz/api/directory/v3/reader"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetManifest.
func (s *Reader) GetManifest(ctx context.Context, req *dsr.GetManifestRequest) (*dsr.GetManifestResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetManifest not implemented")
}

// GetModel.
func (s *Reader) GetModel(ctx context.Context, req *dsr.GetModelRequest) (*dsr.GetModelResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetModel not implemented")
}
