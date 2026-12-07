package homey

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/evcc-io/evcc/api"
	"github.com/evcc-io/evcc/util"
	"github.com/evcc-io/evcc/util/request"
	"github.com/evcc-io/evcc/util/transport"
)

// cacheDuration bundles the reads of one control cycle into a single request per device
const cacheDuration = time.Second

// Connection is a connection to the Homey Pro local Web API
type Connection struct {
	*request.Helper
	uri string

	mu      sync.Mutex
	devices map[string]func() (Device, error)
}

// NewConnection creates a Homey connection authenticated with an API key
func NewConnection(log *util.Logger, uri, token string, insecure bool) (*Connection, error) {
	uri = util.DefaultScheme(strings.TrimRight(uri, "/"), "http")
	if uri == "" {
		return nil, errors.New("missing uri")
	}
	if token == "" {
		return nil, errors.New("missing token")
	}

	log.Redact(token)

	c := &Connection{
		Helper:  request.NewHelper(log),
		uri:     uri,
		devices: make(map[string]func() (Device, error)),
	}

	base := c.Client.Transport
	if insecure {
		base = request.NewTripper(log, transport.Insecure())
	}
	c.Client.Transport = transport.BearerAuth(token, base)

	return c, nil
}

// Devices returns all devices of the Homey
func (c *Connection) Devices() (map[string]Device, error) {
	var res map[string]Device
	err := c.GetJSON(c.uri+"/api/manager/devices/device/", &res)
	return res, err
}

func (c *Connection) device(id string) (Device, error) {
	var res Device
	err := c.GetJSON(fmt.Sprintf("%s/api/manager/devices/device/%s", c.uri, url.PathEscape(id)), &res)
	return res, err
}

// Device returns a single device, cached for the duration of a control cycle
func (c *Connection) Device(id string) (Device, error) {
	c.mu.Lock()
	g, ok := c.devices[id]
	if !ok {
		g = util.Cached(func() (Device, error) { return c.device(id) }, cacheDuration)
		c.devices[id] = g
	}
	c.mu.Unlock()

	return g()
}

// FloatValue returns a numeric capability value. A leading minus sign inverts the value.
func (c *Connection) FloatValue(id, capability string) (float64, error) {
	capability, invert := strings.CutPrefix(capability, "-")

	d, err := c.Device(id)
	if err != nil {
		return 0, err
	}

	res, err := d.FloatValue(capability)
	if invert {
		res = -res
	}

	return res, err
}

// SetValue sets a capability value
func (c *Connection) SetValue(id, capability string, value any) error {
	uri := fmt.Sprintf("%s/api/manager/devices/device/%s/capability/%s", c.uri, url.PathEscape(id), url.PathEscape(capability))

	req, err := request.New(http.MethodPut, uri, request.MarshalJSON(map[string]any{"value": value}), request.JSONEncoding)
	if err != nil {
		return err
	}

	_, err = c.DoBody(req)
	return err
}

// FloatValue returns a numeric capability value
func (d Device) FloatValue(capability string) (float64, error) {
	c, ok := d.CapabilitiesObj[capability]
	if !ok {
		return 0, fmt.Errorf("device %s has no capability %s", d.Name, capability)
	}

	f, ok := c.Value.(float64)
	if !ok || math.IsNaN(f) || math.IsInf(f, 0) {
		// null until the device reports a first value
		return 0, api.ErrNotAvailable
	}

	return f, nil
}

// BoolValue returns a boolean capability value
func (d Device) BoolValue(capability string) (bool, error) {
	c, ok := d.CapabilitiesObj[capability]
	if !ok {
		return false, fmt.Errorf("device %s has no capability %s", d.Name, capability)
	}

	b, ok := c.Value.(bool)
	if !ok {
		return false, api.ErrNotAvailable
	}

	return b, nil
}
