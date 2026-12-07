package meter

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/evcc-io/evcc/api"
	"github.com/evcc-io/evcc/api/implement"
	"github.com/evcc-io/evcc/util"
	"github.com/evcc-io/evcc/util/homey"
)

func init() {
	registry.AddCtx("homey", NewHomeyFromConfig)
}

// NewHomeyFromConfig creates a Homey meter from generic config
func NewHomeyFromConfig(ctx context.Context, other map[string]any) (api.Meter, error) {
	cc := struct {
		URI          string
		Token        string
		Insecure     bool
		Device       string
		Usage        string
		Power        string
		Energy       string
		ReturnEnergy string
		Soc          string

		// pv
		pvMaxACPower `mapstructure:",squash"`

		// battery
		batteryCapacity     `mapstructure:",squash"`
		batterySocLimitsCtx `mapstructure:",squash"`
		batteryPowerLimits  `mapstructure:",squash"`
	}{}

	if err := util.DecodeOther(other, &cc); err != nil {
		return nil, err
	}

	if cc.batterySocLimitsCtx.MinSoc == nil {
		cc.batterySocLimitsCtx.MinSoc = 0
	}
	if cc.batterySocLimitsCtx.MaxSoc == nil {
		cc.batterySocLimitsCtx.MaxSoc = 100
	}

	conn, err := homey.NewConnection(util.NewLogger("homey"), cc.URI, cc.Token, cc.Insecure)
	if err != nil {
		return nil, err
	}

	if cc.Device == "" {
		return nil, errors.New("missing device")
	}

	// capabilities are resolved on first successful read, so a Homey that is offline at startup does not fail evcc
	var (
		mu       sync.Mutex
		resolved *homeyCapabilities
	)

	capabilities := func() (homeyCapabilities, error) {
		mu.Lock()
		defer mu.Unlock()

		if resolved != nil {
			return *resolved, nil
		}

		d, err := conn.Device(cc.Device)
		if err != nil {
			return homeyCapabilities{}, err
		}

		res := homeyDefaults(cc.Usage, d)
		res.power = cmp.Or(cc.Power, res.power)
		res.energy = cmp.Or(cc.Energy, res.energy)
		res.returnEnergy = cmp.Or(cc.ReturnEnergy, res.returnEnergy)
		res.soc = cmp.Or(cc.Soc, res.soc)
		resolved = &res

		return res, nil
	}

	value := func(capability func(homeyCapabilities) string) func() (float64, error) {
		return func() (float64, error) {
			caps, err := capabilities()
			if err != nil {
				return 0, err
			}

			c := capability(caps)
			if c == "" {
				return 0, api.ErrNotAvailable
			}

			return conn.FloatValue(cc.Device, c)
		}
	}

	m, _ := NewConfigurable(value(func(c homeyCapabilities) string { return c.power }))

	implement.Has(m, implement.MeterEnergy(value(func(c homeyCapabilities) string { return c.energy })))
	implement.Has(m, implement.MeterReturnEnergy(value(func(c homeyCapabilities) string { return c.returnEnergy })))

	if cc.Usage == "battery" || cc.Soc != "" {
		socLimiter, err := cc.batterySocLimitsCtx.Decorator(ctx)
		if err != nil {
			return nil, err
		}

		implement.Has(m, implement.Battery(value(func(c homeyCapabilities) string { return c.soc })))
		implement.May(m, implement.BatteryCapacity(cc.batteryCapacity.Decorator()))
		implement.May(m, implement.BatterySocLimiter(socLimiter))
		implement.May(m, implement.BatteryPowerLimiter(cc.batteryPowerLimits.Decorator()))

		return m, nil
	}

	implement.May(m, implement.MaxACPowerGetter(cc.pvMaxACPower.Decorator()))

	return m, nil
}

type homeyCapabilities struct {
	power, energy, returnEnergy, soc string
}

// homeyDefaults picks the capabilities a device offers for the given usage.
// Homey reports battery power positive when charging, evcc expects positive when discharging.
func homeyDefaults(usage string, d homey.Device) homeyCapabilities {
	first := func(candidates ...string) string {
		for _, c := range candidates {
			if _, ok := d.CapabilitiesObj[strings.TrimPrefix(c, "-")]; ok {
				return c
			}
		}
		return ""
	}

	res := homeyCapabilities{
		power: "measure_power",
	}

	switch usage {
	case "grid":
		res.energy = first("meter_power.imported", "meter_power.import", "meter_power")
		res.returnEnergy = first("meter_power.exported", "meter_power.export")
	case "battery":
		res.power = "-measure_power"
		// some battery apps report import/export from the battery's perspective
		res.energy = first("meter_power.discharged", "meter_power.export")
		res.returnEnergy = first("meter_power.charged", "meter_power.import")
		res.soc = first("measure_battery")
	default:
		res.energy = first("meter_power")
	}

	return res
}
