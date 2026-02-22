package repelio

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Todo
// get a user's repositories
// get commit for a sepcific time range

const (
	githubBaseUrl = "https://api.github.com"
	perPage       = 100
	page          = 1
	sort          = "updated"
	direction     = "desc"
)

func NewGithubClient(apiKey string) *Github {
	return &Github{APIKey: &apiKey}
}

func (g *Github) GetUserRepos(username string, opts GithubRepoOptions) (*[]GithubRepository, error) {

	// form the initial url
	endpoint := "/users/" + username + "/repos"

	// set the default values
	currentPage := page
	if opts.Page > 0 {
		currentPage = opts.Page
	}

	currentPerPage := perPage
	if opts.PerPage > 0 {
		currentPerPage = opts.PerPage
	}

	currentSort := sort
	if opts.Sort != "" {
		currentSort = opts.Sort
	}

	currentDirection := direction
	if opts.Direction != "" {
		currentDirection = opts.Direction
	}

	// add the query params
	query := url.Values{}
	query.Set("per_page", strconv.Itoa(currentPerPage))
	query.Set("page", strconv.Itoa(currentPage))
	query.Set("sort", currentSort)
	query.Set("direction", currentDirection)

	// update the endpoint
	endpoint = endpoint + "?" + query.Encode()

	fmt.Println(endpoint)

	// make the request
	githubClient := NewClient(*g.APIKey, githubBaseUrl)
	resp, err := githubClient.Get(endpoint)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	//read data from the body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.New("Error reading response body: " + err.Error())
	}

	//check for response
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {

		fmt.Println(string(body))
		var failed Error
		err = json.Unmarshal(body, &failed)
		if err != nil {
			return nil, errors.New("Error decoding failed JSON: " + err.Error())
		}
		return nil, errors.New("received non-200 response" + failed.Message)
	}

	// convert to JSON object and return it
	var responseData []GithubRepository
	err = json.Unmarshal(body, &responseData)
	if err != nil {
		return nil, errors.New("Error decoding JSON: " + err.Error())
	}

	//return data
	return &responseData, nil
}

func (g *Github) GetUserCommitsOverView(username string, owner string, repo string) (*[]GithubCommitResponse, error) {
	// form the initial url
	endpoint := "/repos/" + owner + "/" + repo + "/commits"

	// add the query params
	query := url.Values{}
	query.Set("author", username)
	query.Set("per_page", strconv.Itoa(perPage))

	// get the time range
	// startTime, endTime := getTimeRange()
	// query.Set("since", startTime.Format(time.RFC3339))
	// query.Set("until", endTime.Format(time.RFC3339))

	// update the endpoint
	endpoint = endpoint + "?" + query.Encode()

	fmt.Println(endpoint)

	// make the request
	githubClient := NewClient(*g.APIKey, githubBaseUrl)
	resp, err := githubClient.Get(endpoint)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	//read data from the body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.New("Error reading response body: " + err.Error())
	}

	//check for response
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		var failed Error
		err = json.Unmarshal(body, &failed)
		if err != nil {
			return nil, errors.New("Error decoding failed JSON: " + err.Error())
		}
		return nil, errors.New("received non-200 response" + failed.Message)
	}

	// convert to JSON object and return it
	var responseData []GithubCommitResponse
	err = json.Unmarshal(body, &responseData)
	if err != nil {
		return nil, errors.New("Error decoding JSON: " + err.Error())
	}

	// return data
	return &responseData, nil
}

func (g *Github) GetUserCommit(username string, repo string, sha string) (*GithubCommitResponse, error) {
	// form the initial url
	endpoint := "/repos/" + username + "/" + repo + "/commits/" + sha

	fmt.Println(endpoint)

	// make the request
	githubClient := NewClient(*g.APIKey, githubBaseUrl)
	resp, err := githubClient.Get(endpoint)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	//read data from the body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.New("Error reading response body: " + err.Error())
	}

	//check for response
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		var failed Error
		err = json.Unmarshal(body, &failed)
		if err != nil {
			return nil, errors.New("Error decoding failed JSON: " + err.Error())
		}
		return nil, errors.New("received non-200 response" + failed.Message)
	}

	// convert to JSON object and return it
	var responseData GithubCommitResponse
	err = json.Unmarshal(body, &responseData)
	if err != nil {
		return nil, errors.New("Error decoding JSON: " + err.Error())
	}

	// return data
	return &responseData, nil
}

func (g *Github) GetUserCommitContent(username string, repo string, path string, sha string) (*GithubCommitContent, error) {

	// form the initial url
	endpoint := "/repos" + username + "/" + repo + "/contents" + "/" + path + "?ref=" + sha

	// make the request
	githubClient := NewClient(*g.APIKey, githubBaseUrl)
	resp, err := githubClient.Get(endpoint)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	//read data from the body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.New("Error reading response body: " + err.Error())
	}

	//check for response
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		var failed Error
		err = json.Unmarshal(body, &failed)
		if err != nil {
			return nil, errors.New("Error decoding failed JSON: " + err.Error())
		}
		return nil, errors.New("received non-200 response" + failed.Message)
	}

	// convert to JSON object and return it
	var responseData GithubCommitContent
	err = json.Unmarshal(body, &responseData)
	if err != nil {
		return nil, errors.New("Error decoding JSON: " + err.Error())
	}

	// return data
	return &responseData, nil
}

func (g *Github) DecodeContent(username string, repo string, path string, sha string) (string, error) {

	resp, err := g.GetUserCommitContent(username, repo, path, sha)
	if err != nil {
		return "", err
	}

	return decodeContent(*resp.Content, *resp.Encoding)
}


func (g *Github) SummarizeUserCommits(username, owner, repo string) (string, error) {
	// get the user commits for preious week
    commits, err := g.GetUserCommitsOverView(username, owner, repo)
    if err != nil {
        return "", err
    }

	// fmt.Println(commits)

	// initialize the summary
    var summary []string
    for _, commit := range *commits {
		// make network call to fetch commit details
        commitDetail, err := g.GetUserCommit(username, repo, commit.SHA)
        if err != nil {
            continue // skip bad commit
        }

		// add the headers which includes commit sha, message and date
        lines := []string{
            "Commit: " + commitDetail.SHA,
            "Message: " + commitDetail.Commit.Message,
            "Date: " + commitDetail.Commit.Author.Date.Format(time.RFC3339),
        }

		// add the content of the filkes
        for _, file := range *commitDetail.Files {
            patch := file.Patch
            if patch == "" {
                patch = "[full content not fetched]"
            }
			content :="File: "+file.Filename+"\nStatus: "+file.Status+"\nPatch: "+patch
            lines = append(lines, content)
        }

        summary = append(summary, strings.Join(lines, "\n"))
    }

	// fmt.Println(summary)

    return strings.Join(summary, "\n\n---\n\n"), nil
}