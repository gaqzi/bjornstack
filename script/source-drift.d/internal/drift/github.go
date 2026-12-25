package drift

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// compareFileLimit is the most files GitHub's compare lists; a list that long
// may be cut off.
const compareFileLimit = 300

// GitHub reads sources on github.com through its API.
type GitHub struct {
	client    *http.Client
	api       string
	token     string
	userAgent string
}

// NewGitHub returns a GitHub that requests the API at the base URL api with
// client, sending token when it is not empty.
func NewGitHub(client *http.Client, api, token string) *GitHub {
	return &GitHub{client: client, api: strings.TrimSuffix(api, "/"), token: token, userAgent: "source-drift"}
}

type compareResponse struct {
	Status string `json:"status"`
	Files  []struct {
		Filename         string `json:"filename"`
		Status           string `json:"status"`
		PreviousFilename string `json:"previous_filename"`
		Patch            string `json:"patch"`
	} `json:"files"`
}

// Compare compares repo, as "github.com/owner/name", between pin and HEAD. It
// fails when the request does, when pin has diverged from HEAD and when the
// list of files may be cut off.
func (g *GitHub) Compare(ctx context.Context, repo, pin string) (Comparison, error) {
	owner, name, _ := strings.Cut(strings.TrimPrefix(repo, "github.com/"), "/")
	base := g.api + "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(name)
	body, err := g.get(ctx, base+"/compare/"+url.PathEscape(pin)+"...HEAD", "application/vnd.github+json")
	if err != nil {
		return nil, fmt.Errorf("compare: %w", err)
	}
	var response compareResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("decode the comparison of %s with HEAD: %w", pin, err)
	}
	if response.Status == "diverged" {
		return nil, fmt.Errorf("pin %s has diverged from HEAD", pin)
	}
	if len(response.Files) >= compareFileLimit {
		return nil, fmt.Errorf("the comparison lists %d files and may be cut off", len(response.Files))
	}
	changes := map[string]Change{}
	for _, file := range response.Files {
		switch file.Status {
		case "removed":
			changes[file.Filename] = Change{Gone: true}
		case "renamed":
			changes[file.PreviousFilename] = Change{Gone: true}
		default:
			changes[file.Filename] = Change{Patch: file.Patch}
		}
	}
	return &gitHubComparison{github: g, base: base, pin: pin, changes: changes, files: map[string]string{}}, nil
}

func (g *GitHub) get(ctx context.Context, address, accept string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("build the request for %s: %w", address, err)
	}
	request.Header.Set("Accept", accept)
	request.Header.Set("User-Agent", g.userAgent)
	if g.token != "" {
		request.Header.Set("Authorization", "Bearer "+g.token)
	}
	response, err := g.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("request %s: %w", address, err)
	}
	defer func() { _ = response.Body.Close() }() // a read body; closing it cannot lose data
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read the response of %s: %w", address, err)
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("request %s: %s: %s", address, response.Status, oneLine(string(body)))
	}
	return body, nil
}

// oneLine keeps text from outside on the one line a failure is reported on.
func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

type gitHubComparison struct {
	github    *GitHub
	base, pin string
	changes   map[string]Change
	// files holds the files already read at the pin.
	files map[string]string
}

func (c *gitHubComparison) Change(_ context.Context, path string) (Change, bool, error) {
	change, changed := c.changes[path]
	return change, changed, nil
}

func (c *gitHubComparison) File(ctx context.Context, path string) (string, error) {
	if content, ok := c.files[path]; ok {
		return content, nil
	}
	address := c.base + "/contents/" + (&url.URL{Path: path}).EscapedPath() + "?ref=" + url.QueryEscape(c.pin)
	body, err := c.github.get(ctx, address, "application/vnd.github.raw+json")
	if err != nil {
		return "", fmt.Errorf("get %s at %s: %w", path, c.pin, err)
	}
	c.files[path] = string(body)
	return string(body), nil
}
