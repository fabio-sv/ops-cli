package utils

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/google/go-github/v84/github"
)

type PullRequest struct {
	Repository string    `json:"repository"`
	Number     int       `json:"number"`
	Title      string    `json:"title"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
	Url        string    `json:"url"`
}

type PullRequestList struct {
	PRs []PullRequest
}

func (l PullRequestList) ColumnNames() []string { return []string{"REPO", "TITLE", "URL", "UPDATED"} }

func (l PullRequestList) MaxColumnsWidths() []int { return []int{40, 50, 100, 20} }

func (l PullRequestList) Data() [][]string {
	data := [][]string{}

	for _, pr := range l.PRs {
		data = append(data, []string{
			pr.Repository,
			pr.Title,
			pr.Url,
			fmt.Sprintf("%sd", strconv.FormatFloat(time.Since(pr.UpdatedAt).Abs().Hours()/24, 'f', 0, 64)),
		})
	}

	return data
}

func GetGitHubClient() (*github.Client, error) {
	ghCmd := exec.Command(
		"gh",
		"auth",
		"token",
	)

	out, err := ghCmd.Output()

	if err != nil {
		return nil, fmt.Errorf("Failed to get GitHub auth token, do you have the GH CLI installed? err: %s", err)
	}

	cleanedToken := strings.TrimSpace(string(out))

	if !strings.HasPrefix(cleanedToken, "gh") {
		return nil, fmt.Errorf("Failed to get GitHub auth token, have you logged in using `gh auth login`? %s", err)
	}

	client := github.NewClient(nil).WithAuthToken(cleanedToken)

	return client, nil
}

func GetCurrentUser(ctx context.Context, client *github.Client) (*github.User, error) {
	user, _, err := client.Users.Get(ctx, "")
	if err != nil {
		return nil, err
	}

	return user, nil
}

func GetPRsForUser(ctx context.Context, client *github.Client, githubOrg string, username string) (*PullRequestList, error) {
	query := fmt.Sprintf("org:%s type:pr state:open author:%s", githubOrg, username)

	result, _, err := client.Search.Issues(ctx, query, &github.SearchOptions{})
	if err != nil {
		return nil, err
	}

	var prs PullRequestList

	for _, pr := range result.Issues {
		repoName := strings.TrimPrefix(*pr.RepositoryURL, fmt.Sprintf("https://api.github.com/repos/%s/", githubOrg))

		prs.PRs = append(prs.PRs, PullRequest{
			Repository: repoName,
			Number:     *pr.Number,
			Title:      *pr.Title,
			CreatedAt:  pr.CreatedAt.Time,
			UpdatedAt:  pr.UpdatedAt.Time,
			Url:        *pr.HTMLURL,
		})
	}

	return &prs, nil
}
