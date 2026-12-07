package homey

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/evcc-io/evcc/server/service"
	"github.com/evcc-io/evcc/util"
)

func init() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /devices", getDevices)

	service.Register("homey", mux)
}

func getDevices(w http.ResponseWriter, req *http.Request) {
	q := req.URL.Query()

	var insecure bool
	if s := q.Get("insecure"); s != "" {
		var err error
		if insecure, err = strconv.ParseBool(s); err != nil {
			jsonError(w, http.StatusBadRequest, err)
			return
		}
	}

	conn, err := NewConnection(util.NewLogger("homey"), q.Get("uri"), q.Get("token"), insecure)
	if err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}

	devices, err := conn.Devices()
	if err != nil {
		jsonError(w, http.StatusBadRequest, err)
		return
	}

	var capabilities []string
	if s := q.Get("capability"); s != "" {
		capabilities = strings.Split(s, ",")
	}

	// short cache: hints carry live values
	w.Header().Set("Cache-control", "max-age=30")
	jsonWrite(w, deviceOptions(devices, capabilities, q.Get("class")))
}

// deviceOptions lists devices offering any of the capabilities. Devices of the given class are marked as match.
func deviceOptions(devices map[string]Device, capabilities []string, class string) []service.Option {
	res := make([]service.Option, 0, len(devices))

	for _, d := range devices {
		idx := slices.IndexFunc(capabilities, func(c string) bool {
			_, ok := d.CapabilitiesObj[c]
			return ok
		})
		if len(capabilities) > 0 && idx < 0 {
			continue
		}

		o := service.Option{
			Value: d.ID,
			Label: strings.TrimSpace(d.Name),
			Match: class == "" || d.Class == class,
		}

		if idx >= 0 {
			c := d.CapabilitiesObj[capabilities[idx]]
			if c.Value != nil {
				o.Hint = strings.TrimSpace(fmt.Sprintf("%v %s", c.Value, c.Units))
			}
		}

		res = append(res, o)
	}

	slices.SortFunc(res, func(a, b service.Option) int {
		return cmp.Or(cmp.Compare(a.Label, b.Label), cmp.Compare(a.Value, b.Value))
	})

	return res
}

func jsonWrite(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, status int, err error) {
	w.WriteHeader(status)
	jsonWrite(w, util.ErrorAsJson(err))
}
