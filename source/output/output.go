package output

import (
	"fmt"

	"github.com/mkafonso/dependabot/source/updates"
)

func Header(msg string) {
	fmt.Println("\n==", msg, "==")
}

func Info(msg string) {
	fmt.Println(msg)
}

func Render(name string, currentVersion string, upd updates.Update) {
	curr := currentVersion
	if curr == "" || curr == "unknown" {
		curr = "desconhecida"
	}

	latest := upd.Latest
	if latest == "" {
		latest = "desconhecida"
	}

	switch upd.Strategy {
	case "update seguro":
		fmt.Printf("✅ %s (%s → %s) → %s\n", name, curr, latest, upd.Strategy)
	default:
		fmt.Printf("🚨 %s (%s → %s) → %s\n", name, curr, latest, upd.Strategy)
	}
}
