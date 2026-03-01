# Repelio

Repelio is a Go-based application designed to interact with GitHub's API to list repositories and generate intelligent summaries of user commits using LLMs (Large Language Models). Built with the [Fiber](https://gofiber.io/) web framework, it provides a clean API for repository management and automated changelog generation.

## Features

- **GitHub Repository Listing**: Fetch all public repositories for a specific GitHub user.
- **Commit Summarization**: Analyze user commits within a specific repository and generate a concise changelog.
- **LLM Integration**: Supports multiple LLM providers (defaulting to Ollama) for intelligent text generation.
- **Pagination & Sorting**: Built-in support for paginated repo listing with custom sorting options.

## Technology Stack

- **Language**: Go 1.24.4
- **Web Framework**: [Fiber v2](https://github.com/gofiber/fiber)
- **AI/LLM Tools**: [LangChainGo](https://github.com/tmc/langchaingo), Tiktoken
- **API**: GitHub REST API

## Getting Started

### Prerequisites

- Go 1.24+ installed.
- [Ollama](https://ollama.ai/) (if using the default LLM provider).
- (Optional) A GitHub Personal Access Token for higher rate limits.

### Installation

1. Clone the repository:

   ```bash
   git clone https://github.com/berryboylb/repelio
   cd repelio
   ```

2. Install dependencies:

   ```bash
   go mod tidy
   ```

3. (Optional) Install [reflex](https://github.com/cespare/reflex) for hot-reloading.

### Running the App

Start the server using `reflex`:

```bash
reflex -c .reflex
```

The server will start on `http://localhost:3000`.

> [!NOTE]
> **API Authentication**: This application does not use a `.env` file for GitHub authentication. Instead, provide your GitHub Personal Access Token directly in the `api_key` query parameter for each request.

## API Endpoints

### GitHub Endpoints

#### `GET /api/github/repos`

Fetches repositories for a given user.

- **Query Params**:
  - `username` (required): GitHub username.
  - `api_key` (optional): GitHub personal access token.
  - `page` (optional): Page number.
  - `per_page` (optional): Results per page.
  - `sort` (optional): `created`, `updated`, `pushed`, `full_name`.
  - `direction` (optional): `asc`, `desc`.

#### `POST /api/github/summarize`

Generates a summary of commits for a repository.

- **Request Body**:
  ```json
  {
    "api_key": "your-github-token",
    "username": "github-user",
    "repo": "repo-name",
    "owner": "repo-owner",
    "options": {
      "range": {
        "start_date": "YYYY-MM-DD",
        "end_date": "YYYY-MM-DD"
      },
      "llm_provider": "ollama"
    }
  }
  ```

## Project Structure

- `cmd/`: Main entry point.
- `app/`: Fiber application initialization and routing.
- `api/`: API response handlers and common utilities.
- `internal/`: Core business logic.
  - `controller/`: Request handlers.
  - `repelio/`: Service layer for GitHub and LLM interactions.

## License

[MIT License](LICENSE)
