package directory

import (
	"bytes"
	"context"

	dsr "github.com/aserto-dev/topaz/api/directory/v3/reader"
)

func (c *Client) GetModel(ctx context.Context) (*bytes.Reader, error) {
	resp, err := c.Reader.GetModel(ctx, &dsr.GetModelRequest{})
	if err != nil {
		return nil, err
	}

	buf, err := resp.GetModel().GetData().MarshalJSON()
	if err != nil {
		return nil, err
	}

	return bytes.NewReader(buf), nil
}
