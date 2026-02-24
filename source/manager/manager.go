package manager

import "os"

type Manager string

const (
	NPM  Manager = "npm"
	YARN Manager = "yarn"
)

func Detect() Manager {
	if _, err := os.Stat("yarn.lock"); err == nil {
		return YARN
	}

	if _, err := os.Stat("package-lock.json"); err == nil {
		return NPM
	}

	panic("no supported lockfile found")
}
