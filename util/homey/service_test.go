package homey

import (
	"testing"

	"github.com/evcc-io/evcc/server/service"
	"github.com/stretchr/testify/assert"
)

func device(id, name, class string, caps map[string]any) Device {
	d := Device{ID: id, Name: name, Class: class, CapabilitiesObj: make(map[string]Capability)}
	for c, v := range caps {
		d.CapabilitiesObj[c] = Capability{ID: c, Units: "W", Value: v}
	}
	return d
}

func TestDeviceOptions(t *testing.T) {
	devices := map[string]Device{
		"1": device("1", "Solar", "solarpanel", map[string]any{"measure_power": 800.0}),
		"2": device("2", "Lamp", "light", map[string]any{"onoff": true}),
		"3": device("3", "Battery", "battery", map[string]any{"measure_power": nil}),
	}

	assert.Equal(t, []service.Option{
		{Value: "3", Label: "Battery"},
		{Value: "1", Label: "Solar", Hint: "800 W", Match: true},
	}, deviceOptions(devices, []string{"measure_power"}, "solarpanel"))

	assert.Len(t, deviceOptions(devices, nil, ""), 3)
}
