package hue

import (
	"fmt"

	"github.com/amimof/huego"
)

type Bridge struct {
	*huego.Bridge
}

type Light struct {
	*huego.Light
}

func DiscoverBridge() (*Bridge, error) {
	bridge, err := huego.Discover()
	if err != nil {
		return nil, err
	}

	return &Bridge{bridge}, nil
}

func CreateUser(bridge *Bridge) (string, error) {
	user, err := bridge.CreateUser("huegollama")
	if err != nil {
		fmt.Println("Error creating user (did you press the bridge button?):", err)
		return "", err
	}
	return user, nil
}

func GetBridge(bridgeIP string, username string) (*Bridge, error) {
	if bridgeIP == "" || username == "" {
		fmt.Println("Bridge IP or username not found in .env file, discovering bridge...")
		bridge, err := DiscoverBridge()
		if err != nil {
			return nil, err
		}

		fmt.Printf("Found bridge at %s\n", bridge.Host)

		user, err := CreateUser(bridge)
		if err != nil {
			return nil, err
		}

		bridge = &Bridge{bridge.Login(user)}

		fmt.Printf("Logged in! Your username is: %s\n", user)

		return bridge, nil
	}

	bridge := huego.New(bridgeIP, username)

	return &Bridge{bridge}, nil
}

func ListLights(bridge *Bridge) ([]Light, error) {
	lights, err := bridge.GetLights()
	if err != nil {
		return nil, err
	}

	// Convert []huego.Light to []Light
	result := make([]Light, len(lights))
	for i := range lights {
		result[i] = Light{&lights[i]}
	}

	return result, nil
}

type LightStatus struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	IsOn  bool   `json:"is_on"`
	Color string `json:"color"` // Simple color description
}
