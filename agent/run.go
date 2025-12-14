package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"huegollama/hue"

	"github.com/ollama/ollama/api"
)

const ModelName = "llama3.1"

type LightCallArgs struct {
	LightID int `json:"lightID"`
	LightStateUpdate
}

// RunAgent handles the full conversation loop with the LLM.
func RunAgent(ctx context.Context, Bridge *hue.Bridge, client *api.Client, prompt string) error {
	// 1. Define the available tools
	tools := []api.Tool{
		GetLightListTool(),
		GetLightControlTool(),
	}

	// 2. Start the conversation with the user's prompt
	messages := []api.Message{
		{Role: "system", Content: "You are a helpful home assistant that can control Philips Hue lights, You MUST use the available tools when a user request requires action or information about the lights."},
		{Role: "user", Content: prompt},
	}

	// Loop to handle the function calling process
	for {
		// 3. Request chat completion with tools
		stream := true
		req := &api.ChatRequest{
			Model:    ModelName,
			Messages: messages,
			Tools:    tools, // Include the tools in the request
			Stream:   &stream,
		}

		var fullResponse api.Message

		fmt.Print("\n🤖 Agent: ")

		err := client.Chat(ctx, req, func(resp api.ChatResponse) error {
			// Concatenate all chunks to build the final message object
			fullResponse.Role = resp.Message.Role
			fullResponse.Content += resp.Message.Content
			fullResponse.ToolCalls = append(fullResponse.ToolCalls, resp.Message.ToolCalls...)

			// Print the text content chunk immediately for a live experience
			fmt.Print(resp.Message.Content)

			return nil // Continue streaming
		})

		if err != nil {
			return fmt.Errorf("ollama chat stream error: %w", err)
		}

		// 3. The streaming is complete. Check the *full* message for tool calls.
		messages = append(messages, fullResponse) // Add the LLM's full message to history

		// 4. Check for a Tool Call
		if len(fullResponse.ToolCalls) > 0 {
			fmt.Println()

			// The LLM wants to call a function (tool)
			toolCall := fullResponse.ToolCalls[0]
			functionName := toolCall.Function.Name
			argsJSON := toolCall.Function.Arguments
			fmt.Printf("... calling function: %s ...\n", functionName)

			// Execute the function
			var toolOutput interface{}

			switch functionName {
			case "ListAllLights":
				lights, listErr := ListAllLights(Bridge)
				if listErr != nil {
					// In a real app, handle this error better
					toolOutput = map[string]string{"error": listErr.Error()}
				} else {
					toolOutput = lights // This will be marshaled to JSON
				}

			case "ControlLight":
				var args LightCallArgs
				// argsJSON is a map, need to marshal to bytes first
				argsBytes, err := json.Marshal(argsJSON)
				if err != nil {
					toolOutput = map[string]string{"error": fmt.Sprintf("failed to serialize arguments: %v", err)}
				} else if err := json.Unmarshal(argsBytes, &args); err != nil {
					toolOutput = map[string]string{"error": fmt.Sprintf("failed to parse arguments for ControlLight: %v", err)}
				} else {
					// Execute the new control function
					if controlErr := ControlLight(Bridge, args.LightID, args.LightStateUpdate); controlErr != nil {
						toolOutput = map[string]string{"error": controlErr.Error()}
					} else {
						toolOutput = map[string]string{"success": fmt.Sprintf("Light ID %d controlled successfully.", args.LightID)}
					}
				}
			default:
				toolOutput = map[string]string{"error": fmt.Sprintf("Unknown tool: %s", functionName)}
			}

			// Marshal the function output back to JSON to send to the LLM
			outputJSON, err := json.Marshal(toolOutput)
			if err != nil {
				return fmt.Errorf("failed to marshal tool output: %w", err)
			}

			// 5. Send the function output back to the LLM
			messages = append(messages, api.Message{
				Role:    "tool",
				Content: string(outputJSON),
			})

			fmt.Println("🔧 Function executed. Sending result back to Ollama.")
			// Loop again to let the LLM generate the final response
			continue
		}

		return nil // End of conversation
	}
}
