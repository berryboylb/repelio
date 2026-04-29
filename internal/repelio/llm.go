package repelio

import (
	"context"
	// "fmt"
	"log"
	"os"

	
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/anthropic"
	"github.com/tmc/langchaingo/llms/ollama"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/prompts"
)

const prompt = `
You are a software assistant. 
Your task is to generate a clear, concise changelog from the provided commit summaries.

Each commit summary contains the following fields:
- Commit SHA
- Commit Message
- Commit Date
- Files Changed: filename, status (added/modified/removed), patch (diff)

Commit Summary:
'''
{{.CommitSummary}}
'''

Generate a changelog in markdown style:
- Group changes by type: Added, Modified, Removed
- Provide clear, actionable descriptions for developers
- Use concise, readable markdown format suitable for release notes

Focus on the most important changes first and make it easy for a developer to understand what changed.`

var llmProviders = map[string]bool{
	"ollama":    true,
	"openai":    true,
	"anthropic": true,
}

func GenerateChangelog(commitSummary string, model string) string {

	switch model {
	case "ollama":
		return generateChangelogWithOllama(commitSummary)
	case "openai":
		return generateChangelogWithOpenAI(commitSummary)
	case "anthropic":
		return generateChangelogWithAnthropic(commitSummary)
	case "nvidia":
		return generateChangelogWithNvidia(commitSummary)
	}

	return "[ERROR] Invalid LLM provider"
}

func preparePrompt(commitSummary string) (string, error) {
	// create and inject template
	template := prompts.NewPromptTemplate(prompt, []string{"CommitSummary"})
	message, err := template.Format(map[string]any{
		"CommitSummary": commitSummary,
	})
	if err != nil {
		return "", err
	}

	return message, nil
}

func generateChangelogWithOllama(commitSummary string) string {
	// intialize model
	client, err := ollama.New(ollama.WithModel("glm-5:cloud"))
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// create and inject template
	message, err := preparePrompt(commitSummary)
	if err != nil {
		log.Fatal(err)
	}

	// Construct messages: system + user
	messages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeHuman, message),
	}
	completion, err := client.GenerateContent(ctx, messages)
	if err != nil {
		log.Fatal(err)
	}

	return completion.Choices[0].Content
}

func generateChangelogWithOpenAI(commitSummary string) string {
	client, err := openai.New()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	// create and inject template
	message, err := preparePrompt(commitSummary)
	if err != nil {
		log.Fatal(err)
	}

	// Construct messages: system + user
	messages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeHuman, message),
	}
	completion, err := client.GenerateContent(ctx, messages)
	if err != nil {
		log.Fatal(err)
	}

	return completion.Choices[0].Content
}

func generateChangelogWithAnthropic(commitSummary string) string {
	client, err := anthropic.New()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	// create and inject template
	message, err := preparePrompt(commitSummary)
	if err != nil {
		log.Fatal(err)
	}

	// Construct messages: system + user
	messages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeHuman, message),
	}
	completion, err := client.GenerateContent(ctx, messages)
	if err != nil {
		log.Fatal(err)
	}

	return completion.Choices[0].Content
}

func generateChangelogWithNvidia(commitSummary string) string {
	client, err := openai.New(
		openai.WithBaseURL("https://integrate.api.nvidia.com/v1"),
		openai.WithModel("moonshotai/kimi-k2.5"),
		openai.WithToken(os.Getenv("OPEN_API_KEY")),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	// create and inject template
	message, err := preparePrompt(commitSummary)
	if err != nil {
		log.Fatal(err)
	}

	// Construct messages: system + user
	messages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeHuman, message),
	}
	completion, err := client.GenerateContent(ctx, messages)
	if err != nil {
		log.Fatal(err)
	}

	return completion.Choices[0].Content
}
