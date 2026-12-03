package paging

import (
	"bytes"
	"encoding/base64"
	"encoding/gob"
	"fmt"
	"net/http"

	"github.com/aserto-dev/topaz/pkg/directory/derr"
	cerr "github.com/aserto-dev/topaz/pkg/errors"

	"google.golang.org/grpc/codes"
)

const (
	// DefaultPageSize default pagination page size.
	DefaultPageSize = int32(100)
	// MinPageSize minimum pagination page size.
	MinPageSize = int32(1)
	// MaxPageSize maximum pagination page size.
	MaxPageSize = int32(1000)
	// ServerSetPageSize .
	ServerSetPageSize = int32(0)
	// SingleResultSet (INTERNAL USE ONLY).
	SingleResultSet = int32(-1)
	// TotalsOnlyResultSet .
	TotalsOnlyResultSet = int32(-2)
)

var errPaginationSizeMsg string = fmt.Sprintf("pagination size must be >= %d and <= %d, default=%d", MinPageSize, MaxPageSize, DefaultPageSize)

var ErrPaginationSize = cerr.NewAsertoError("E11000", codes.InvalidArgument, http.StatusBadRequest, errPaginationSizeMsg)

// CheckPageSize, used by PaginationRequest validator.
func CheckPageSize(input int32) error {
	if input < MinPageSize || input > MaxPageSize {
		return ErrPaginationSize.Msgf("current=%d", input)
	}

	return nil
}

// PageSize validator.
func PageSize(input int32) int32 {
	switch {
	case input == SingleResultSet:
		return SingleResultSet
	case input == TotalsOnlyResultSet:
		return TotalsOnlyResultSet
	case input == ServerSetPageSize:
		return DefaultPageSize
	case input < MinPageSize:
		return MinPageSize
	case input > MaxPageSize:
		return MaxPageSize
	default:
		return input
	}
}

type Cursor struct {
	OptsHash uint64
	Keys     []string
}

func DecodeCursor(encoded string) (*Cursor, error) {
	bin, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, derr.ErrInvalidCursor
	}

	reader := bytes.NewReader(bin)
	dec := gob.NewDecoder(reader)

	var cursor Cursor

	if err := dec.Decode(&cursor); err != nil {
		return nil, derr.ErrInvalidCursor
	}

	return &cursor, nil
}

func (c *Cursor) Encode() (string, error) {
	buf := bytes.Buffer{}
	enc := gob.NewEncoder(&buf)

	if err := enc.Encode(c); err != nil {
		return "", err
	}

	return base64.RawStdEncoding.EncodeToString(buf.Bytes()), nil
}
