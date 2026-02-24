package updates

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type Update struct {
	Current  string
	Latest   string
	Strategy string
}

func Check(name string, current string) Update {
	latest := fetchLatest(name)

	if latest == "" {
		return Update{
			Current:  current,
			Latest:   "desconhecida",
			Strategy: "não foi possível consultar registry",
		}
	}

	if isMajorUpgrade(current, latest) {
		return Update{
			Current:  current,
			Latest:   latest,
			Strategy: "possível breaking change → usar overrides/resolutions",
		}
	}

	return Update{
		Current:  current,
		Latest:   latest,
		Strategy: "update seguro",
	}
}

func fetchLatest(pkg string) string {
	cmd := exec.Command("npm", "view", pkg, "version", "--json")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}

	var version string
	if err := json.Unmarshal(out, &version); err != nil {
		return ""
	}

	version = strings.TrimSpace(version)
	if version == "null" {
		return ""
	}

	return version
}

func isMajorUpgrade(current, latest string) bool {
	if current == "" || current == "unknown" || latest == "" || latest == "unknown" {
		return true
	}

	return major(current) != major(latest)
}

func major(v string) int {
	parts := strings.Split(v, ".")
	if len(parts) == 0 || parts[0] == "" {
		return 0
	}

	var m int
	fmt.Sscanf(parts[0], "%d", &m)
	return m
}
