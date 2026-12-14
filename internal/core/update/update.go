package update

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const (
	binaryName    = "tie"
	checksumsName = "checksums.txt"
)

type Release struct {
	Version   string
	Archive   string
	Checksums string
}

func (r Release) archiveName() string { return filepath.Base(r.Archive) }

func MachineArch() string {
	if runtime.GOARCH == "amd64" {
		return "x86_64"
	}

	return runtime.GOARCH
}

func ArchiveName(arch string) string { return "tie_Darwin_" + arch + ".tar.gz" }

func Latest(client *http.Client, latestURL, arch string) (Release, error) {
	body, err := fetch(client, latestURL)

	if err != nil {
		return Release{}, err
	}

	var latest struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}

	if err := json.Unmarshal(body, &latest); err != nil {
		return Release{}, err
	}

	release := Release{Version: latest.Tag}

	for _, asset := range latest.Assets {
		switch asset.Name {
		case ArchiveName(arch):
			release.Archive = asset.URL
		case checksumsName:
			release.Checksums = asset.URL
		}
	}

	if release.Archive == "" || release.Checksums == "" {
		return Release{}, fmt.Errorf("release %s has no %s with checksums", latest.Tag, ArchiveName(arch))
	}

	return release, nil
}

func Newer(current, latest string) bool {
	have, okHave := parseVersion(current)
	want, okWant := parseVersion(latest)

	if !okHave || !okWant {
		return false
	}

	for i := range have {
		if have[i] != want[i] {
			return want[i] > have[i]
		}
	}

	return false
}

func parseVersion(v string) ([3]int, bool) {
	var parts [3]int
	fields := strings.Split(strings.TrimPrefix(v, "v"), ".")

	if len(fields) != len(parts) {
		return parts, false
	}

	for i, field := range fields {
		n, err := strconv.Atoi(field)

		if err != nil {
			return parts, false
		}

		parts[i] = n
	}

	return parts, true
}
