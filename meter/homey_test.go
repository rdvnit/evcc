package meter

import (
	"testing"

	"github.com/evcc-io/evcc/util/homey"
	"github.com/stretchr/testify/assert"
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
