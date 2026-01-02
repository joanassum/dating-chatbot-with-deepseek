# Virtual Dating Bot with DeepSeek AI

A command-line application written in Go that allows you to chat with a virtual boyfriend or girlfriend using the DeepSeek AI API.

## Features

- Interactive chat with a virtual partner
- Customizable partner name, gender, and persona
- Command-line interface with flags for customization
- Environment variable configuration for API key
- Conversation history management
- Help system with tips and commands

## Prerequisites

- Go 1.19 or higher
- DeepSeek API key (get one from [DeepSeek Platform](https://platform.deepseek.com/))

## Installation

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd dating-bot-with-deepseek
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Create a `.env` file with your API key:
   ```bash
   echo "DEEPSEEK_API_KEY=your_api_key_here" > .env
   ```

## Usage

### Basic Usage
```bash
./dating-bot
```

This will start a chat with the default virtual boyfriend named "Alex".

### Customizing Your Partner
```bash
# Chat with a virtual girlfriend named Emma
./dating-bot -name=Emma -gender=girlfriend

# Chat with a creative partner named Jordan
./dating-bot -name=Jordan -persona="A creative musician who loves art and philosophy"

# Show help message
./dating-bot -help
```

### Available Flags
- `-name`: Name of your virtual partner (default: "Alex")
- `-gender`: Gender of your virtual partner - "boyfriend" or "girlfriend" (default: "boyfriend")
- `-persona`: Persona description for your virtual partner
- `-help`: Show help message

### Chat Commands
During the conversation, you can use the following commands:
- `exit` or `quit`: End the conversation
- `clear`: Clear chat history
- `help`: Show available commands and tips

## Project Structure

```
dating-bot-with-deepseek/
├── main.go              # Main application code
├── go.mod              # Go module definition
├── go.sum              # Dependency checksums
├── .env               # Environment variables (not in git)
├── .gitignore         # Git ignore file
└── README.md          # This file
```

## Code Overview

### Key Components

1. **DeepSeekClient**: Handles API communication with DeepSeek
2. **VirtualPartner**: Manages the virtual partner's persona and conversation
3. **Chat Interface**: Interactive command-line chat system

### API Integration

The application uses the DeepSeek Chat API with the following configuration:
- Model: `deepseek-chat`
- Endpoint: `https://api.deepseek.com/chat/completions`
- Authentication: Bearer token from `DEEPSEEK_API_KEY` environment variable

## Environment Variables

Create a `.env` file in the project root with:
```
DEEPSEEK_API_KEY=your_api_key_here
```

**Important**: Never commit your `.env` file to version control. It's already included in `.gitignore`.

## Building from Source

```bash
# Build the application
go build -o dating-bot

# Run tests (if any)
go test ./...
```

## Example Conversation

```
🤖 Virtual Dating Bot with DeepSeek AI
========================================
Creating your virtual boyfriend named Alex...
Persona: A caring, funny, and adventurous person who loves deep conversations, hiking, and trying new foods. You're always supportive and know how to make your partner smile.
========================================

💖 Welcome to your virtual dating experience!
💬 You're now chatting with Alex, your virtual boyfriend.
Type 'exit' or 'quit' to end the conversation.
Type 'clear' to clear chat history.
Type 'help' to see available commands.
==================================================

You: Hi Alex! How are you today?
Alex: Hey there! 😊 I'm doing great, thanks for asking! Just been thinking about our last conversation and how much I enjoy talking with you. How's your day going so far?

You: It's been good! I was thinking we could go hiking this weekend.
Alex: That sounds amazing! 🏞️ I'd love to go hiking with you. There's this beautiful trail I've been wanting to check out - it has a stunning waterfall at the end. What do you think?
```

## Troubleshooting

### Common Issues

1. **API Key Error**: Ensure your `.env` file contains a valid `DEEPSEEK_API_KEY`
2. **Network Issues**: Check your internet connection and firewall settings
3. **Rate Limiting**: The DeepSeek API may have rate limits for free tier users

### Debug Mode

For debugging, you can add verbose logging by modifying the `main.go` file.

## License

This project is for educational purposes. Use responsibly.

## Disclaimer

This application is a demonstration of AI integration and should not be used as a substitute for real human relationships. Always prioritize genuine human connections.

## Contributing

Feel free to fork the repository and submit pull requests with improvements!
