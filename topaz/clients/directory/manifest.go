package directory

import (
	"bytes"
	"context"
	"io"

	dsr "github.com/aserto-dev/topaz/api/directory/v3/reader"
	dsw "github.com/aserto-dev/topaz/api/directory/v3/writer"
)

func (c *Client) GetManifest(ctx context.Context) (*bytes.Reader, error) {
	resp, err := c.Reader.GetManifest(ctx, &dsr.GetManifestRequest{})
	if err != nil {
		return nil, err
	}

	resp.GetManifest().GetData()

	return bytes.NewReader(resp.GetManifest().GetData()), nil
}

func (c *Client) SetManifest(ctx context.Context, r io.Reader) error {
	buf, _ := io.ReadAll(r)

	if _, err := c.Writer.SetManifest(ctx, &dsw.SetManifestRequest{Data: buf}); err != nil {
		return err
	}

	return nil
}

func (c *Client) DeleteManifest(ctx context.Context) error {
	_, err := c.Writer.DeleteManifest(ctx, &dsw.DeleteManifestRequest{})

	return err
}
