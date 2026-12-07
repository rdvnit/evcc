package homey

// Device is a Homey device as returned by the local Web API
type Device struct {
	ID              string                `json:"id"`
	Name            string                `json:"name"`
	Class           string                `json:"class"`
	Available       bool                  `json:"available"`
	Capabilities    []string              `json:"capabilities"`
	CapabilitiesObj map[string]Capability `json:"capabilitiesObj"`
}

// Capability is a single device capability including its current value
type Capability struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Title string `json:"title"`
	Units string `json:"units"`
	Value any    `json:"value"`
}
