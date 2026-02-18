package meteomatics

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientRequestBIN(t *testing.T) {
	s := newTestServer(
		t,
		"/2016-12-20T00:00:00ZP2D:P1D/t_2m:C/50,10/bin",
		"testdata/binary_response.bin",
	)

	data, err := NewClient(WithBaseURL(s.URL)).RequestBIN(
		context.Background(),
		TimePeriod{
			Start:    time.Date(2016, 12, 20, 0, 0, 0, 0, time.UTC),
			Duration: 2 * 24 * time.Hour,
			Step:     24 * time.Hour,
		},
		Parameter{
			Name:  ParameterTemperature,
			Level: LevelMeters(2),
			Units: UnitsCelsius,
		},
		Point{
			Lat: 50,
			Lon: 10,
		},
		&RequestOptions{},
	)

	require.NoError(t, err)
	assert.Equal(t, []byte("BIN_RESPONSE_V1\n"), data)
}
