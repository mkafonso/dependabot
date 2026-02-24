package audit

import (
	"bufio"
	"encoding/json"
	"os/exec"
	"strings"

	"github.com/mkafonso/dependabot/source/manager"
)

type Package struct {
	Name    string
	Version string
}

type Result struct {
	Packages []Package
}

func Run(mgr manager.Manager, severity string) Result {
	if mgr == manager.YARN {
		return runYarn(severity)
	}
	return runNpm(severity)
}

func runNpm(severity string) Result {
	cmd := exec.Command("npm", "audit", "--json", "--audit-level="+severity)

	out, err := cmd.Output()
	if err != nil {
		return Result{}
	}

	var raw map[string]interface{}
	json.Unmarshal(out, &raw)

	vulns, ok := raw["vulnerabilities"].(map[string]interface{})
	if !ok {
		return Result{}
	}

	var result Result

	for name := range vulns {
		version := getInstalledVersionNpm(name)

		result.Packages = append(result.Packages, Package{
			Name:    name,
			Version: version,
		})
	}

	return result
}

func runYarn(severity string) Result {
	cmd := exec.Command("yarn", "audit", "--level", severity, "--json")

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return Result{}
	}

	if err := cmd.Start(); err != nil {
		return Result{}
	}

	var result Result
	seen := map[string]bool{}

	scanner := bufio.NewScanner(stdout)

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.Contains(line, "auditAdvisory") {
			continue
		}

		var evt map[string]interface{}
		if err := json.Unmarshal([]byte(line), &evt); err != nil {
			continue
		}

		data := evt["data"].(map[string]interface{})
		advisory := data["advisory"].(map[string]interface{})
		module := advisory["module_name"].(string)

		version := "unknown"
		if findings, ok := data["findings"].([]interface{}); ok && len(findings) > 0 {
			if f, ok := findings[0].(map[string]interface{}); ok {
				if ver, ok := f["version"].(string); ok {
					ver = strings.TrimSpace(ver)
					if ver != "" {
						version = ver
					}
				}
			}
		}

		if version == "unknown" {
			version = getInstalledVersionNpm(module)
		}

		if !seen[module] {
			seen[module] = true
			result.Packages = append(result.Packages, Package{
				Name:    module,
				Version: version,
			})
		}
	}

	cmd.Wait()
	return result
}

func ExtractPackages(result Result) []Package {
	return result.Packages
}

func getInstalledVersionNpm(pkg string) string {
	cmd := exec.Command("npm", "ls", pkg, "--json")

	out, err := cmd.CombinedOutput()
	if err != nil && len(out) == 0 {
		return "unknown"
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(out, &raw); err != nil {
		return "unknown"
	}

	deps, ok := raw["dependencies"].(map[string]interface{})
	if !ok {
		return "unknown"
	}

	if v := findVersionInDeps(deps, pkg); v != "" {
		return v
	}

	return "unknown"
}

func findVersionInDeps(deps map[string]interface{}, pkg string) string {
	for name, v := range deps {
		dep, ok := v.(map[string]interface{})
		if !ok {
			continue
		}

		if name == pkg {
			if ver, ok := dep["version"].(string); ok {
				ver = strings.TrimSpace(ver)
				if ver != "" {
					return ver
				}
			}
		}

		if child, ok := dep["dependencies"].(map[string]interface{}); ok {
			if ver := findVersionInDeps(child, pkg); ver != "" {
				return ver
			}
		}
	}

	return ""
}
