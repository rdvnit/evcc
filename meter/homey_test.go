package meter

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/evcc-io/evcc/api"
	"github.com/evcc-io/evcc/util/homey"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHomeyDefaults(t *testing.T) {
	d := func(caps ...string) homey.Device {
		res := homey.Device{CapabilitiesObj: make(map[string]homey.Capability)}
		for _, c := range caps {
			res.CapabilitiesObj[c] = homey.Capability{ID: c}
		}
		return res
	}

	for _, tc := range []struct {
		usage  string
		device homey.Device
		res    homeyCapabilities
	}{
		{"grid", d("measure_power", "meter_power.imported", "meter_power.exported", "meter_power"),
			homeyCapabilities{power: "measure_power", energy: "meter_power.imported", returnEnergy: "meter_power.exported"}},
		{"grid", d("measure_power", "meter_power"),
			homeyCapabilities{power: "measure_power", energy: "meter_power"}},
		{"pv", d("measure_power", "meter_power"),
			homeyCapabilities{power: "measure_power", energy: "meter_power"}},
		{"battery", d("measure_power", "measure_battery", "meter_power.charged", "meter_power.discharged"),
			homeyCapabilities{power: "-measure_power", energy: "meter_power.discharged", returnEnergy: "meter_power.charged", soc: "measure_battery"}},
		{"battery", d("measure_power", "measure_battery", "meter_power", "meter_power.import", "meter_power.export"),
			homeyCapabilities{power: "-measure_power", energy: "meter_power.export", returnEnergy: "meter_power.import", soc: "measure_battery"}},
		{"aux", d("measure_power"),
			homeyCapabilities{power: "measure_power"}},
	} {
		assert.Equal(t, tc.res, homeyDefaults(tc.usage, tc.device), tc.usage)
	}
}

func TestHomeyMeter(t *testing.T) {
	online := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !online {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte(`{"id":"bat","capabilitiesObj":{
			"measure_power":{"value":500},
			"measure_battery":{"value":42},
			"meter_power.import":{"value":10},
			"meter_power.export":{"value":8}}}`))
	}))
	defer srv.Close()

	m, err := NewHomeyFromConfig(t.Context(), map[string]any{
		"uri": srv.URL, "token": "secret", "device": "bat", "usage": "battery",
	})
	require.NoError(t, err, "offline Homey must not fail creation")

	_, err = m.CurrentPower()
	require.Error(t, err)

	online = true
	time.Sleep(1100 * time.Millisecond) // device cache

	p, err := m.CurrentPower()
	require.NoError(t, err)
	assert.Equal(t, -500.0, p)

	bat, ok := api.Cap[api.Battery](m)
	require.True(t, ok)
	soc, err := bat.Soc()
	require.NoError(t, err)
	assert.Equal(t, 42.0, soc)

	me, ok := api.Cap[api.MeterEnergy](m)
	require.True(t, ok)
	e, err := me.TotalEnergy()
	require.NoError(t, err)
	assert.Equal(t, 8.0, e)
}
