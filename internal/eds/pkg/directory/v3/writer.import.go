package v3

import (
	dsw "github.com/aserto-dev/topaz/api/directory/v3/writer"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Writer) Import(stream grpc.BidiStreamingServer[dsw.ImportRequest, dsw.ImportResponse]) error {
	return status.Error(codes.Unimplemented, "method Import not implemented")
}
