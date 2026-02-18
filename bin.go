package meteomatics

import "context"

// RequestBIN requests a data in binary format.
func (c *Client) RequestBIN(ctx context.Context, ts TimeStringer, ps ParameterStringer, ls LocationStringer, options *RequestOptions) ([]byte, error) {
	return c.Request(ctx, ts, ps, ls, FormatBIN, options)
}
