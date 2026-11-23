package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/mod/semver"
)

const (
	apiTimeout = 10 * time.Second
	apiLimit   = 8 << 20
)

type release struct {
	Tag        string  `json:"tag_name"`
	Prerelease bool    `json:"prerelease"`
	Assets     []asset `json:"assets"`
}

type asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

func (r *release) tag() string {
	if r == nil {
		return ""
	}

	return r.Tag
}

// url returns the download address of the asset called name, or "" when the release has none.
func (r *release) url(name string) string {
	for _, a := range r.Assets {
		if a.Name == name {
			return a.URL
		}
	}

	return ""
}

// releases lists the published releases. The first page holds the hundred most recent, which is enough to find the newest.
func (u *Updater) releases(ctx context.Context) ([]release, error) {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()

	body, err := u.get(ctx, "https://api.github.com/repos/"+repo+"/releases?per_page=100", true, apiLimit)
	if err != nil {
		return nil, err
	}

	var rs []release
	if err := json.Unmarshal(body, &rs); err != nil {
		return nil, fmt.Errorf("unreadable release list: %w", err)
	}

	return rs, nil
}

// newest returns the highest full release and the highest release of any kind; either is nil when there is none.
func newest(rs []release) (stable, anyKind *release) {
	for i := range rs {
		r := &rs[i]
		if !semver.IsValid(r.Tag) {
			continue
		}

		if anyKind == nil || semver.Compare(r.Tag, anyKind.Tag) > 0 {
			anyKind = r
		}

		if !r.Prerelease && (stable == nil || semver.Compare(r.Tag, stable.Tag) > 0) {
			stable = r
		}
	}

	return stable, anyKind
}

// get fetches url, reading at most limit bytes. api marks a GitHub API request, which takes its own headers.
func (u *Updater) get(ctx context.Context, url string, api bool, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "hc-mcp/"+u.version)
	if api {
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("X-GitHub-Api-Version", "2026-03-10")
	}

	resp, err := u.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s answered %s", url, resp.Status)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}

	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s is larger than %d bytes", url, limit)
	}

	return data, nil
}
