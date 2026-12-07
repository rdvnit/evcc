package homey

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/evcc-io/evcc/api"
	"github.com/evcc-io/evcc/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const deviceJSON = `{
	"id": "abc",
	"name": "P1 meter",
	"class": "sensor",
	"available": true,
	"capabilities": ["measure_power", "meter_power.imported", "measure_battery"],
	"capabilitiesObj": {
		"measure_power": {"id": "measure_power", "type": "number", "units": "W", "value": 1234.5},
		"meter_power.imported": {"id": "meter_power.imported", "type": "number", "units": "kWh", "value": 4321},
		"measure_battery": {"id": "measure_battery", "type": "number", "units": "%", "value": null}
	}
}`

func TestFloatValue(t *testing.T) {
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		assert.Equal(t, "/api/manager/devices/device/abc", r.URL.Path)
		w.Write([]byte(deviceJSON))
	}))
	defer srv.Close()

	conn, err := NewConnection(util.NewLogger("test"), srv.URL, "secret", false)
	require.NoError(t, err)

	f, err := conn.FloatValue("abc", "measure_power")
	require.NoError(t, err)
	assert.Equal(t, 1234.5, f)
	assert.Equal(t, "Bearer secret", auth)

	f, err = conn.FloatValue("abc", "-measure_power")
	require.NoError(t, err)
	assert.Equal(t, -1234.5, f)

	_, err = conn.FloatValue("abc", "measure_battery")
	assert.ErrorIs(t, err, api.ErrNotAvailable)

	_, err = conn.FloatValue("abc", "measure_temperature")
	assert.Error(t, err)
}

func TestNewConnection(t *testing.T) {
	_, err := NewConnection(util.NewLogger("test"), "", "secret", false)
	assert.Error(t, err)

	_, err = NewConnection(util.NewLogger("test"), "192.168.1.10", "", false)
	assert.EqualError(t, err, "missing token")
}
