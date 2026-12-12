package v3

import (
	"context"

	dsw "github.com/aserto-dev/topaz/api/directory/v3/writer"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SetManifest.
func (s *Writer) SetManifest(ctx context.Context, req *dsw.SetManifestRequest) (*dsw.SetManifestResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method SetManifest not implemented")
}

// DeleteManifest.
func (s *Writer) DeleteManifest(ctx context.Context, req *dsw.DeleteManifestRequest) (*dsw.DeleteManifestResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method DeleteManifest not implemented")
}
