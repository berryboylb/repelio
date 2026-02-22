package repelio

import (
	"context"
	"log"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/ollama"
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

func GenerateChangelog(commitSummary string, model string) string {

	switch model {
	case "ollama":
		return generateChangelogWithOllama(commitSummary)
	default:
		return "[ERROR] Invalid LLM provider"
	}

}

func generateChangelogWithOllama(commitSummary string) string {
    // intialize model
    client, err := ollama.New(ollama.WithModel("glm-5:cloud"))
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()
    // create and inject template 
    template := prompts.NewPromptTemplate(prompt, []string{"CommitSummary"})
    message, err := template.Format(map[string]any{
        "CommitSummary": commitSummary,
    })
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
