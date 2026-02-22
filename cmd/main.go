package main

import (
	"fmt"
	"log"

	"github/berryboylb/repelio/internal/repelio"
)

func main() {

	// query the user repos
	client := repelio.NewGithubClient("")
	resp, err := client.GetUserRepos("berryboylb", repelio.GithubRepoOptions{})
	if err != nil {
		log.Fatal(err)
	}

	// select the first and print it out
	if resp == nil || len(*resp) == 0 {
		fmt.Println("No repos found")
		return
	}

	firstRepo := (*resp)[0]
	// fmt.Println(firstRepo)

	// summarize commits
	commits, err := client.SummarizeUserCommits("berryboylb", "berryboylb", firstRepo.Name)
	if err != nil {
		log.Fatal(err)
	}
	// fmt.Println(commits)


	// feed to llm
	changelog := repelio.GenerateChangelog(commits, "ollama")
	fmt.Println(changelog)
}
