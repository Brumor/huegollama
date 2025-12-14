package agent

import (
	"fmt"
	"huegollama/hue"
)

func ListAllLights(Bridge *hue.Bridge) ([]hue.LightStatus, error) {
	lights, err := hue.ListLights(Bridge)
	if err != nil {
		return nil, fmt.Errorf("error retrieving lights: %w", err)
	}

	var results []hue.LightStatus
	for _, l := range lights {
		color := "White"
		if l.State.Hue > 0 {
			color = "Color"
		}

		results = append(results, hue.LightStatus{
			ID:    l.ID,
			Name:  l.Name,
			IsOn:  l.State.On,
			Color: color,
		})
	}
	return results, nil
}

// LightStateUpdate defines the parameters that can be passed to the Hue Bridge.
// We use pointers here so we can distinguish between a value that is NOT provided
// (nil) and a value that IS provided (e.g., setting brightness to 0).
type LightStateUpdate struct {
	On    *bool   `json:"on,omitempty"`
	Bri   *uint8  `json:"bri,omitempty"`   // Brightness (1-254)
	Hue   *uint16 `json:"hue,omitempty"`   // Hue (0-65535)
	Sat   *uint8  `json:"sat,omitempty"`   // Saturation (0-254)
	Alert *string `json:"alert,omitempty"` // Example: "select" for a blink
}

// ControlLight applies the given state update to a specific light.
func ControlLight(Bridge *hue.Bridge, lightID int, update LightStateUpdate) error {
	// Fetch the current light state first to perform a safe partial update
	// avoiding overwriting fields with zero-values if huego.State uses value types.
	light, err := Bridge.GetLight(lightID)
	if err != nil {
		return fmt.Errorf("failed to get light %d details: %w", lightID, err)
	}

	// Start with the current state
	state := light.State

	// Apply updates passed in the request
	if update.On != nil {
		state.On = *update.On
	}
	if update.Bri != nil {
		state.Bri = *update.Bri
	}
	if update.Hue != nil {
		state.Hue = *update.Hue
	}
	if update.Sat != nil {
		state.Sat = *update.Sat
	}
	if update.Alert != nil {
		state.Alert = *update.Alert
	}

	// Use the huego bridge client to set the state
	_, err = Bridge.SetLightState(lightID, *state)
	if err != nil {
		return fmt.Errorf("failed to set state for light %d: %w", lightID, err)
	}

	return nil
}
