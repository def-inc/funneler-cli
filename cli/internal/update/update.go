package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	defaultRepository = "def-inc/funneler-cli"
	releasePrefix     = "funnel-cli-"
	cacheFileName     = "update-check.json"
	checkInterval     = 24 * time.Hour
)

type Cache struct {
	CheckedAt     time.Time `json:"checked_at"`
	LatestVersion string    `json:"latest_version,omitempty"`
}

type Release struct {
	TagName string `json:"tag_name"`
}

type Client struct {
	HTTPClient *http.Client
	Repository string
	Now        func() time.Time
	CacheDir   func() (string, error)
}

func NewClient() *Client {
	return &Client{HTTPClient: http.DefaultClient, Repository: defaultRepository, Now: time.Now, CacheDir: os.UserCacheDir}
}

func (c *Client) Check(ctx context.Context) (string, error) {
	if cached, ok := c.readCache(); ok && c.Now().Sub(cached.CheckedAt) < checkInterval {
		return cached.LatestVersion, nil
	}

	release, err := c.latestRelease(ctx)
	if err != nil {
		// A failed check is also cached so a GitHub outage cannot cause a request
		// on every CLI invocation.
		_ = c.writeCache(Cache{CheckedAt: c.Now()})
		return "", err
	}
	latest := strings.TrimPrefix(release.TagName, releasePrefix)
	_ = c.writeCache(Cache{CheckedAt: c.Now(), LatestVersion: latest})
	return latest, nil
}

func (c *Client) latestRelease(ctx context.Context) (Release, error) {
	client := c.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+c.Repository+"/releases/latest", nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("latest release request failed: %s", resp.Status)
	}
	var release Release
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return Release{}, err
	}
	if !strings.HasPrefix(release.TagName, releasePrefix) {
		return Release{}, fmt.Errorf("latest release has unexpected tag %q", release.TagName)
	}
	return release, nil
}

func (c *Client) readCache() (Cache, bool) {
	path, err := c.cachePath()
	if err != nil {
		return Cache{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Cache{}, false
	}
	var cache Cache
	if json.Unmarshal(data, &cache) != nil || cache.CheckedAt.IsZero() {
		return Cache{}, false
	}
	return cache, true
}

func (c *Client) writeCache(cache Cache) error {
	path, err := c.cachePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(cache)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".update-check-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func (c *Client) cachePath() (string, error) {
	dir, err := c.CacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "funnel", cacheFileName), nil
}

func IsNewer(current, latest string) bool {
	current = strings.TrimPrefix(strings.TrimSpace(current), "v")
	latest = strings.TrimPrefix(strings.TrimSpace(latest), "v")
	if current == "" || current == "dev" || latest == "" || latest == "dev" {
		return false
	}
	return compareVersions(current, latest) < 0
}

func compareVersions(a, b string) int {
	aParts, aPre := versionParts(a)
	bParts, bPre := versionParts(b)
	for i := 0; i < 3; i++ {
		if aParts[i] != bParts[i] {
			if aParts[i] < bParts[i] {
				return -1
			}
			return 1
		}
	}
	if aPre == bPre {
		return 0
	}
	if aPre == "" {
		return 1
	}
	if bPre == "" {
		return -1
	}
	return strings.Compare(aPre, bPre)
}

func versionParts(version string) ([3]int, string) {
	var parts [3]int
	base, pre, _ := strings.Cut(version, "-")
	for i, part := range strings.Split(base, ".") {
		if i >= 3 {
			break
		}
		var value int
		_, _ = fmt.Sscanf(part, "%d", &value)
		parts[i] = value
	}
	return parts, pre
}

func (c *Client) Upgrade(ctx context.Context, out io.Writer, jsonOutput bool) error {
	release, err := c.release(ctx)
	if err != nil {
		return err
	}
	asset := assetName()
	var assetURL string
	var checksumURL string
	for _, item := range release.Assets {
		switch item.Name {
		case asset:
			assetURL = item.BrowserDownloadURL
		case "checksums.txt":
			checksumURL = item.BrowserDownloadURL
		}
	}
	if assetURL == "" || checksumURL == "" {
		return fmt.Errorf("release %s is missing %s or checksums.txt", release.TagName, asset)
	}

	binary, err := c.download(ctx, assetURL)
	if err != nil {
		return err
	}
	checksums, err := c.download(ctx, checksumURL)
	if err != nil {
		return err
	}
	expected, err := checksumFor(checksums, asset)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(binary)
	if !strings.EqualFold(expected, hex.EncodeToString(sum[:])) {
		return errors.New("downloaded binary checksum verification failed")
	}
	if err := replaceExecutable(binary); err != nil {
		return err
	}
	if jsonOutput {
		_, _ = fmt.Fprintf(out, "{\"success\":true,\"version\":%q}\n", strings.TrimPrefix(release.TagName, releasePrefix))
	} else {
		_, _ = fmt.Fprintf(out, "Updated funnel to %s\n", strings.TrimPrefix(release.TagName, releasePrefix))
	}
	return nil
}

type releaseResponse struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

func (c *Client) release(ctx context.Context) (releaseResponse, error) {
	client := c.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+c.Repository+"/releases/latest", nil)
	if err != nil {
		return releaseResponse{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return releaseResponse{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return releaseResponse{}, fmt.Errorf("latest release request failed: %s", resp.Status)
	}
	var release releaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return releaseResponse{}, err
	}
	return release, nil
}

func (c *Client) download(ctx context.Context, url string) ([]byte, error) {
	client := c.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed: %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func checksumFor(data []byte, asset string) (string, error) {
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && filepath.Base(fields[len(fields)-1]) == asset {
			return fields[0], nil
		}
	}
	return "", fmt.Errorf("checksum for %s not found", asset)
}

func assetName() string {
	name := fmt.Sprintf("funnel-%s-%s", runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
}

func replaceExecutable(data []byte) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	dir := filepath.Dir(executable)
	tmp, err := os.CreateTemp(dir, ".funnel-upgrade-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o755); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, executable)
}
