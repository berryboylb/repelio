package controller

import (
	"strconv"

	"github/berryboylb/repelio/api"
	repelio "github/berryboylb/repelio/internal/repelio"

	"github.com/gofiber/fiber/v2"
)

func GetUserRepos(c *fiber.Ctx) error {

	// check for username
	username := c.Query("username")
	if username == "" {
		return api.RespondWithError(c, fiber.StatusBadRequest, "Github Username is required")
	}

	// optional query params
	apiKey := c.Query("api_key")
	page := c.Query("page")
	perPage := c.Query("per_page")
	sort := c.Query("sort")
	direction := c.Query("direction")

	// convert to page and perpage to int and initalize error
	var err error
	pageInt, perPageInt := 0, 0
	if page != "" {
		pageInt, err = strconv.Atoi(page)
		if err != nil {
			return api.RespondWithError(c, fiber.StatusBadRequest, "Invalid page query param")
		}
	}
	if perPage != "" {
		perPageInt, err = strconv.Atoi(perPage)
		if err != nil {
			return api.RespondWithError(c, fiber.StatusBadRequest, "Invalid per_page query param")
		}
	}

	// initalize the client
	client := repelio.NewGithubClient(apiKey)

	// get the user repos
	resp, err := client.GetUserRepos(username, repelio.GithubRepoOptions{
		Page:      pageInt,
		PerPage:   perPageInt,
		Sort:      sort,
		Direction: direction,
	})
	if err != nil {
		return api.RespondWithError(c, fiber.StatusBadRequest, err.Error())
	}

	// return success message
	return api.RespondWithSuccess(c, fiber.StatusOK, resp)
}

func Summarize(c *fiber.Ctx) error {

	// extract request options
	var req repelio.ISummarize
	if err := c.BodyParser(&req); err != nil {
		return api.RespondWithError(c, fiber.StatusBadRequest, "Invalid request payload")
	}

	// initalize the client
	client := repelio.NewGithubClient(req.ApiKey)

	// get the user commits
	commits, err := client.SummarizeUserCommits(req.Username, req.Owner, req.Repo, req.Options.Range)
	if err != nil {
		return api.RespondWithError(c, fiber.StatusBadRequest, err.Error())
	}

	// check if we have an empty list so we don't send it to the llm
	if len(commits) == 0 {
		return api.RespondWithError(c, fiber.StatusBadRequest, "No commits found")
	}

	// set the llm provider
	var llmProvider string
	if req.Options.LlmProvider != nil {
		llmProvider = *req.Options.LlmProvider
	} else {
		llmProvider = "ollama"
	}

	// generate the changelog
	changelog := repelio.GenerateChangelog(commits, llmProvider)

	// return success message
	return api.RespondWithSuccess(c, fiber.StatusOK, changelog)
}
