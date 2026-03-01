package repelio

import (
	"time"
)

// error struct
type Error struct {
	Status           string `json:"status"`
	Message          string `json:"message"`
	DocumentationUrl string `json:"documentation_url"`
}

// this is the request struct
type Request struct {
	APIKey  string
	BaseUrl string
}

// this is the github struct would have extended but go doesn't support
type Github struct {
	APIKey *string
}

// repo options
type GithubRepoOptions struct {
	PerPage   int    `json:"per_page"`
	Page      int    `json:"page"`
	Sort      string `json:"sort"`
	Direction string `json:"direction"`
}

type GithubCommitsOverViewOptions struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

// github owner struct
type GithubOwner struct {
	Login             string `json:"login"`
	ID                int64  `json:"id"`
	NodeID            string `json:"node_id"`
	AvatarURL         string `json:"avatar_url"`
	GravatarID        string `json:"gravatar_id"`
	URL               string `json:"url"`
	HTMLURL           string `json:"html_url"`
	FollowersURL      string `json:"followers_url"`
	FollowingURL      string `json:"following_url"`
	GistsURL          string `json:"gists_url"`
	StarredURL        string `json:"starred_url"`
	SubscriptionsURL  string `json:"subscriptions_url"`
	OrganizationsURL  string `json:"organizations_url"`
	ReposURL          string `json:"repos_url"`
	EventsURL         string `json:"events_url"`
	ReceivedEventsURL string `json:"received_events_url"`
	Type              string `json:"type"`
	UserViewType      string `json:"user_view_type"`
	SiteAdmin         bool   `json:"site_admin"`
}

// github repo struct
type GithubRepository struct {
	ID                        int64       `json:"id"`
	NodeID                    string      `json:"node_id"`
	Name                      string      `json:"name"`
	FullName                  string      `json:"full_name"`
	Private                   bool        `json:"private"`
	Owner                     GithubOwner `json:"owner"`
	HTMLURL                   string      `json:"html_url"`
	Description               string      `json:"description"`
	Fork                      bool        `json:"fork"`
	URL                       string      `json:"url"`
	ForksURL                  string      `json:"forks_url"`
	KeysURL                   string      `json:"keys_url"`
	CollaboratorsURL          string      `json:"collaborators_url"`
	TeamsURL                  string      `json:"teams_url"`
	HooksURL                  string      `json:"hooks_url"`
	IssueEventsURL            string      `json:"issue_events_url"`
	EventsURL                 string      `json:"events_url"`
	AssigneesURL              string      `json:"assignees_url"`
	BranchesURL               string      `json:"branches_url"`
	TagsURL                   string      `json:"tags_url"`
	BlobsURL                  string      `json:"blobs_url"`
	GitTagsURL                string      `json:"git_tags_url"`
	GitRefsURL                string      `json:"git_refs_url"`
	TreesURL                  string      `json:"trees_url"`
	StatusesURL               string      `json:"statuses_url"`
	LanguagesURL              string      `json:"languages_url"`
	StargazersURL             string      `json:"stargazers_url"`
	ContributorsURL           string      `json:"contributors_url"`
	SubscribersURL            string      `json:"subscribers_url"`
	SubscriptionURL           string      `json:"subscription_url"`
	CommitsURL                string      `json:"commits_url"`
	GitCommitsURL             string      `json:"git_commits_url"`
	CommentsURL               string      `json:"comments_url"`
	IssueCommentURL           string      `json:"issue_comment_url"`
	ContentsURL               string      `json:"contents_url"`
	CompareURL                string      `json:"compare_url"`
	MergesURL                 string      `json:"merges_url"`
	ArchiveURL                string      `json:"archive_url"`
	DownloadsURL              string      `json:"downloads_url"`
	IssuesURL                 string      `json:"issues_url"`
	PullsURL                  string      `json:"pulls_url"`
	MilestonesURL             string      `json:"milestones_url"`
	NotificationsURL          string      `json:"notifications_url"`
	LabelsURL                 string      `json:"labels_url"`
	ReleasesURL               string      `json:"releases_url"`
	DeploymentsURL            string      `json:"deployments_url"`
	CreatedAt                 time.Time   `json:"created_at"`
	UpdatedAt                 time.Time   `json:"updated_at"`
	PushedAt                  time.Time   `json:"pushed_at"`
	GitURL                    string      `json:"git_url"`
	SSHURL                    string      `json:"ssh_url"`
	CloneURL                  string      `json:"clone_url"`
	SVNURL                    string      `json:"svn_url"`
	Homepage                  string      `json:"homepage"`
	Size                      int         `json:"size"`
	StargazersCount           int         `json:"stargazers_count"`
	WatchersCount             int         `json:"watchers_count"`
	Language                  *string     `json:"language"`
	HasIssues                 bool        `json:"has_issues"`
	HasProjects               bool        `json:"has_projects"`
	HasDownloads              bool        `json:"has_downloads"`
	HasWiki                   bool        `json:"has_wiki"`
	HasPages                  bool        `json:"has_pages"`
	HasDiscussions            bool        `json:"has_discussions"`
	ForksCount                int         `json:"forks_count"`
	MirrorURL                 *string     `json:"mirror_url"`
	Archived                  bool        `json:"archived"`
	Disabled                  bool        `json:"disabled"`
	OpenIssuesCount           int         `json:"open_issues_count"`
	License                   interface{} `json:"license"`
	AllowForking              bool        `json:"allow_forking"`
	IsTemplate                bool        `json:"is_template"`
	WebCommitSignoffRequired  bool        `json:"web_commit_signoff_required"`
	HasPullRequests           bool        `json:"has_pull_requests"`
	PullRequestCreationPolicy string      `json:"pull_request_creation_policy"`
	Topics                    []string    `json:"topics"`
	Visibility                string      `json:"visibility"`
	Forks                     int         `json:"forks"`
	OpenIssues                int         `json:"open_issues"`
	Watchers                  int         `json:"watchers"`
	DefaultBranch             string      `json:"default_branch"`
}

// github commit response
type GithubCommitResponse struct {
	SHA         string            `json:"sha"`
	NodeID      string            `json:"node_id"`
	Commit      GithubCommit      `json:"commit"`
	URL         string            `json:"url"`
	HTMLURL     string            `json:"html_url"`
	CommentsURL string            `json:"comments_url"`
	Author      *GithubUser       `json:"author"`
	Committer   *GithubUser       `json:"committer"`
	Parents     []GithubParentRef `json:"parents"`
	Stats       *GithubStats      `json:"stats"` // this exists sometimes and doesn't exist other times
	Files       *[]GithubFiles    `json:"files"` // this exists sometimes and doesn't exist other times
}

type GithubFiles struct {
	SHA         string `json:"sha"`
	Filename    string `json:"filename"`
	Status      string `json:"status"`
	Additions   int    `json:"additions"`
	Deletions   int    `json:"deletions"`
	Changes     int    `json:"changes"`
	BlobURL     string `json:"blob_url"`
	RawURL      string `json:"raw_url"`
	ContentsURL string `json:"contents_url"`
	Patch       string `json:"patch"`
}

type GithubStats struct {
	Total     int `json:"total"`
	Additions int `json:"additions"`
	Deletions int `json:"deletions"`
}

type GithubCommit struct {
	Author       GithubCommitAuthor `json:"author"`
	Committer    GithubCommitAuthor `json:"committer"`
	Message      string             `json:"message"`
	Tree         GithubTreeRef      `json:"tree"`
	URL          string             `json:"url"`
	CommentCount int                `json:"comment_count"`
	Verification GithubVerification `json:"verification"`
}

type GithubCommitAuthor struct {
	Name  string    `json:"name"`
	Email string    `json:"email"`
	Date  time.Time `json:"date"`
}

type GithubTreeRef struct {
	SHA string `json:"sha"`
	URL string `json:"url"`
}

type GithubVerification struct {
	Verified   bool       `json:"verified"`
	Reason     string     `json:"reason"`
	Signature  *string    `json:"signature"`
	Payload    *string    `json:"payload"`
	VerifiedAt *time.Time `json:"verified_at"`
}

type GithubUser struct {
	Login             string `json:"login"`
	ID                int64  `json:"id"`
	NodeID            string `json:"node_id"`
	AvatarURL         string `json:"avatar_url"`
	GravatarID        string `json:"gravatar_id"`
	URL               string `json:"url"`
	HTMLURL           string `json:"html_url"`
	FollowersURL      string `json:"followers_url"`
	FollowingURL      string `json:"following_url"`
	GistsURL          string `json:"gists_url"`
	StarredURL        string `json:"starred_url"`
	SubscriptionsURL  string `json:"subscriptions_url"`
	OrganizationsURL  string `json:"organizations_url"`
	ReposURL          string `json:"repos_url"`
	EventsURL         string `json:"events_url"`
	ReceivedEventsURL string `json:"received_events_url"`
	Type              string `json:"type"`
	UserViewType      string `json:"user_view_type"`
	SiteAdmin         bool   `json:"site_admin"`
}

type GithubParentRef struct {
	SHA string `json:"sha"`
	URL string `json:"url"`
}

// commit content

type GithubCommitContent struct {
	Name        string             `json:"name"`
	Path        string             `json:"path"`
	SHA         string             `json:"sha"`
	Size        int                `json:"size"`
	URL         string             `json:"url"`
	HTMLURL     string             `json:"html_url"`
	GitURL      string             `json:"git_url"`
	DownloadURL string             `json:"download_url"`
	Type        string             `json:"type"`     // "file", "dir", etc.
	Content     *string            `json:"content"`  // nullable depending on request
	Encoding    *string            `json:"encoding"` // usually "base64"
	Links       GithubContentLinks `json:"_links"`
}

type GithubContentLinks struct {
	Self string `json:"self"`
	Git  string `json:"git"`
	HTML string `json:"html"`
}

type ISummarizeOptions struct {
	Range       GithubCommitsOverViewOptions `json:"range"`
	LlmProvider *string                      `json:"llm_provider"`
}

type ISummarize struct {
	ApiKey   string            `json:"api_key"`
	Username string            `json:"username"`
	Repo     string            `json:"repo"`
	Owner    string            `json:"owner"`
	Options  ISummarizeOptions `json:"options"`
}
