package main

import (
	"bufio"
	"context"
	"fmt"
	"huegollama/agent"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/ollama/ollama/api"
)

const ModelName = "mistral:7b-instruct"

func main() {
	err := godotenv.Load()
	if err != nil {
		// Log a fatal error if the .env file can't be found or loaded
		log.Fatalf("Error loading .env file: %v. Is the file present?", err)
	}

	bridgeIP := os.Getenv("HUE_BRIDGE_IP")
	username := os.Getenv("HUE_USERNAME")

	app := NewApp(bridgeIP, username)

	ollamaClient, err := api.ClientFromEnvironment()
	if err != nil {
		log.Fatalf("Error creating Ollama client: %v", err)
	}

	fmt.Println("Hue and Ollama clients initialized. Ready for commands.")

	fmt.Println("-----------------------------------------------------")
	fmt.Printf("🏠 Hue Agent Initialized. Model: %s\n", ModelName)
	fmt.Println("Type 'exit' or 'quit' to end the session.")
	fmt.Println("-----------------------------------------------------")

	// --- CLI Interaction Loop ---
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("\n👤 You: ")

		// Read the user's input line
		input, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal("Error reading input:", err)
		}

		// Clean up the input (remove newline/carriage return)
		input = strings.TrimSpace(input)

		// Check for exit commands
		if strings.EqualFold(input, "exit") || strings.EqualFold(input, "quit") {
			fmt.Println("👋 Goodbye!")
			break
		}

		if input == "" {
			continue // Skip if the user just pressed Enter
		}

		// Run the agent with the user's prompt
		ctx := context.Background()
		if err := agent.RunAgent(ctx, &app.Bridge, ollamaClient, input); err != nil {
			fmt.Printf("\n❌ An error occurred during agent processing: %v\n", err)
		}
	}
}
