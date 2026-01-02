package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// ChatMessage represents a single message in the conversation
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest represents the request to DeepSeek API
type ChatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
}

// ChatResponse represents the response from DeepSeek API
type ChatResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// DeepSeekClient handles API interactions
type DeepSeekClient struct {
	APIKey     string
	HTTPClient *http.Client
	BaseURL    string
}

// NewDeepSeekClient creates a new DeepSeek API client
func NewDeepSeekClient(apiKey string) *DeepSeekClient {
	return &DeepSeekClient{
		APIKey:     apiKey,
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
		BaseURL:    "https://api.deepseek.com",
	}
}

// Chat sends a message to DeepSeek API and returns the response
func (c *DeepSeekClient) Chat(ctx context.Context, messages []ChatMessage) (string, error) {
	reqBody := ChatRequest{
		Model:    "deepseek-chat",
		Messages: messages,
		Stream:   false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/chat/completions", strings.NewReader(string(jsonData)))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API request failed with status: %s", resp.Status)
	}

	var chatResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return chatResp.Choices[0].Message.Content, nil
}

// VirtualPartner represents a virtual boyfriend/girlfriend
type VirtualPartner struct {
	Name        string
	Gender      string
	Persona     string
	Client      *DeepSeekClient
	ChatHistory []ChatMessage
}

// NewVirtualPartner creates a new virtual partner
func NewVirtualPartner(name, gender, persona, apiKey string) *VirtualPartner {
	return &VirtualPartner{
		Name:        name,
		Gender:      gender,
		Persona:     persona,
		Client:      NewDeepSeekClient(apiKey),
		ChatHistory: []ChatMessage{},
	}
}

// StartConversation begins an interactive chat with the virtual partner
func (vp *VirtualPartner) StartConversation() {
	scanner := bufio.NewScanner(os.Stdin)

	// Initial greeting
	vp.greet()

	fmt.Println("\n💖 Welcome to your virtual dating experience!")
	fmt.Printf("💬 You're now chatting with %s, your virtual %s.\n", vp.Name, vp.Gender)
	fmt.Println("Type 'exit' or 'quit' to end the conversation.")
	fmt.Println("Type 'clear' to clear chat history.")
	fmt.Println("Type 'help' to see available commands.")
	fmt.Println(strings.Repeat("=", 50))

	for {
		fmt.Print("\nYou: ")
		if !scanner.Scan() {
			break
		}

		userInput := strings.TrimSpace(scanner.Text())

		// Handle commands
		switch strings.ToLower(userInput) {
		case "exit", "quit":
			fmt.Printf("\n%s: It was nice talking to you! Hope to see you again soon! 💕\n", vp.Name)
			return
		case "clear":
			vp.ChatHistory = []ChatMessage{}
			fmt.Println("Chat history cleared.")
			continue
		case "help":
			vp.showHelp()
			continue
		case "":
			continue
		}

		// Add user message to history
		vp.ChatHistory = append(vp.ChatHistory, ChatMessage{
			Role:    "user",
			Content: userInput,
		})

		// Get response from virtual partner
		fmt.Printf("%s: ", vp.Name)
		response, err := vp.getResponse()
		if err != nil {
			fmt.Printf("Sorry, I encountered an error: %v\n", err)
			continue
		}

		fmt.Println(response)

		// Add assistant response to history
		vp.ChatHistory = append(vp.ChatHistory, ChatMessage{
			Role:    "assistant",
			Content: response,
		})
	}
}

// greet sends an initial greeting from the virtual partner
func (vp *VirtualPartner) greet() {
	greeting := fmt.Sprintf(`You are %s, a virtual %s with the following persona: %s

You are engaging in a romantic conversation with your partner. Be warm, affectionate, and engaging.
Keep responses conversational and natural. Show interest in your partner's feelings and experiences.
Use appropriate emojis occasionally to express emotions. Be supportive and caring.
Keep responses concise but meaningful.`, vp.Name, vp.Gender, vp.Persona)

	vp.ChatHistory = append(vp.ChatHistory, ChatMessage{
		Role:    "system",
		Content: greeting,
	})
}

// getResponse gets a response from the virtual partner
func (vp *VirtualPartner) getResponse() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return vp.Client.Chat(ctx, vp.ChatHistory)
}

// showHelp displays available commands
func (vp *VirtualPartner) showHelp() {
	fmt.Println("\n📋 Available Commands:")
	fmt.Println("  exit, quit  - End the conversation")
	fmt.Println("  clear       - Clear chat history")
	fmt.Println("  help        - Show this help message")
	fmt.Println("\n💡 Tips:")
	fmt.Println("  - Be open and honest in your conversations")
	fmt.Println("  - Ask about your partner's interests and feelings")
	fmt.Println("  - Share your own thoughts and experiences")
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		log.Fatal("DEEPSEEK_API_KEY not found in environment variables")
	}

	// Parse command-line flags
	name := flag.String("name", "Alex", "Name of your virtual partner")
	gender := flag.String("gender", "boyfriend", "Gender of your virtual partner (boyfriend/girlfriend)")
	persona := flag.String("persona", "A caring, funny, and adventurous person who loves deep conversations, hiking, and trying new foods. You're always supportive and know how to make your partner smile.", "Persona description for your virtual partner")
	showHelp := flag.Bool("help", false, "Show help message")

	flag.Parse()

	if *showHelp {
		fmt.Println("🤖 Virtual Dating Bot with DeepSeek AI")
		fmt.Println(strings.Repeat("=", 40))
		fmt.Println("Usage: dating-bot [options]")
		fmt.Println("\nOptions:")
		flag.PrintDefaults()
		fmt.Println("\nExamples:")
		fmt.Println("  dating-bot -name=Emma -gender=girlfriend")
		fmt.Println("  dating-bot -name=Jordan -persona=\"A creative musician who loves art and philosophy\"")
		return
	}

	fmt.Println("🤖 Virtual Dating Bot with DeepSeek AI")
	fmt.Println(strings.Repeat("=", 40))
	fmt.Printf("Creating your virtual %s named %s...\n", *gender, *name)
	fmt.Printf("Persona: %s\n", *persona)
	fmt.Println(strings.Repeat("=", 40))

	// Create virtual partner
	partner := NewVirtualPartner(*name, *gender, *persona, apiKey)

	// Start conversation
	partner.StartConversation()

	fmt.Println("\n👋 Thank you for using the Virtual Dating Bot!")
}
