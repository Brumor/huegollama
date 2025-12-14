package agent

import "github.com/ollama/ollama/api"

// GetLightListTool returns the Ollama API tool definition for listing lights.
func GetLightListTool() api.Tool {
	return api.Tool{
		Type: "function",
		Function: api.ToolFunction{
			Name:        "ListAllLights",
			Description: "Retrieves a list of all available Hue lights, including their IDs, names, and current on/off status. Use this whenever the user asks about the status or names of their lights.",
			Parameters: api.ToolFunctionParameters{
				Type:       "object",
				Properties: map[string]api.ToolProperty{},
			},
		},
	}
}

// GetLightControlTool returns the Ollama API tool definition for controlling a single light.
func GetLightControlTool() api.Tool {
	return api.Tool{
		Type: "function",
		Function: api.ToolFunction{
			Name:        "ControlLight",
			Description: "Controls a specific Hue light by ID. Use this for turning lights ON/OFF, setting brightness (1-254), or changing color. Hue is a color value (0-65535). Saturation is intensity (0-254).",
			Parameters: api.ToolFunctionParameters{
				Type: "object",
				Properties: map[string]api.ToolProperty{
					"lightID": api.ToolProperty{
						Type:        []string{"integer"},
						Description: "The unique ID of the light to control.",
					},
					"on": api.ToolProperty{
						Type:        []string{"boolean"},
						Description: "Set to true to turn the light on, false to turn it off.",
					},
					"bri": api.ToolProperty{
						Type:        []string{"integer"},
						Description: "Desired brightness level, ranging from 1 (min) to 254 (max).",
					},
					"hue": api.ToolProperty{
						Type:        []string{"integer"},
						Description: "Desired color hue value, ranging from 0 to 65535.",
					},
					"sat": api.ToolProperty{
						Type:        []string{"integer"},
						Description: "Desired saturation level, ranging from 0 (white/low color) to 254 (vibrant/high color).",
					},
				},
				Required: []string{"lightID"}, // Only lightID is required
			},
		},
	}
}
