package ds

import (
	"github.com/aserto-dev/topaz/api/client"
	"github.com/aserto-dev/topaz/api/client/internal/hosted"
	dse "github.com/aserto-dev/topaz/api/directory/v3/exporter"
	dsi "github.com/aserto-dev/topaz/api/directory/v3/importer"
	dsm "github.com/aserto-dev/topaz/api/directory/v3/model"
	dsr "github.com/aserto-dev/topaz/api/directory/v3/reader"
	dsw "github.com/aserto-dev/topaz/api/directory/v3/writer"
	"github.com/hashicorp/go-multierror"
	"github.com/pkg/errors"
	"google.golang.org/grpc"
)

// Client provides access to the Aserto Directory APIs.
type Client struct {
	// Client for the directory reader service.
	Reader dsr.ReaderClient

	// Client for the directory writer service.
	Writer dsw.WriterClient

	// Client for the directory importer service.
	Importer dsi.ImporterClient

	// Client for the directory exporter service.
	Exporter dse.ExporterClient

	// Client for the directory model service.
	Model dsm.ModelClient

	conns []*grpc.ClientConn
}

// New returns a new Client with the specified options.
func New(opts ...client.ConnectionOption) (*Client, error) {
	options, err := client.NewConnectionOptions(opts...)
	if err != nil {
		return nil, err
	}

	if options.Address == "" {
		options.Address = hosted.HostedDirectoryHostname + hosted.HostedDirectoryGRPCPort
	}

	conn, err := client.Connect(options)
	if err != nil {
		return nil, errors.Wrap(err, "create grpc client failed")
	}

	return &Client{
		Reader:   dsr.NewReaderClient(conn),
		Writer:   dsw.NewWriterClient(conn),
		Importer: dsi.NewImporterClient(conn),
		Exporter: dse.NewExporterClient(conn),
		Model:    dsm.NewModelClient(conn),
		conns:    []*grpc.ClientConn{conn},
	}, nil
}

// FromConnection returns a new Client using an existing connection.
func FromConnection(conn *grpc.ClientConn) *Client {
	return &Client{
		Reader:   dsr.NewReaderClient(conn),
		Writer:   dsw.NewWriterClient(conn),
		Importer: dsi.NewImporterClient(conn),
		Exporter: dse.NewExporterClient(conn),
		Model:    dsm.NewModelClient(conn),
		conns:    []*grpc.ClientConn{conn},
	}
}

// Close closes the underlying connections.
func (c *Client) Close() error {
	var errs error

	for _, conn := range c.conns {
		if err := conn.Close(); err != nil {
			errs = multierror.Append(errs, err)
		}
	}

	return errs
}
