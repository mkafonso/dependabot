package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/mkafonso/dependabot/source/audit"
	"github.com/mkafonso/dependabot/source/manager"
	"github.com/mkafonso/dependabot/source/output"
	"github.com/mkafonso/dependabot/source/updates"
)

func startSpinner(done chan bool) {
	frames := []string{"|", "/", "-", "\\"}
	i := 0
	for {
		select {
		case <-done:
			fmt.Print("\r")
			return
		default:
			fmt.Printf("\rProcessando... %s", frames[i%len(frames)])
			time.Sleep(100 * time.Millisecond)
			i++
		}
	}
}

func Execute() {
	args := os.Args[1:]

	if len(args) == 0 || isHelp(args[0]) {
		printHelp()
		return
	}

	severity := normalizeSeverity(args[0])
	mgr := manager.Detect()

	done := make(chan bool)
	go startSpinner(done)

	result := audit.Run(mgr, severity)

	done <- true
	fmt.Println("\rAuditoria concluída!")

	vulnPkgs := audit.ExtractPackages(result)

	if len(vulnPkgs) == 0 {
		output.Info("No vulnerabilities found")
		return
	}

	output.Header("Vulnerable packages")
	for _, pkg := range vulnPkgs {
		update := updates.Check(pkg.Name, pkg.Version)
		output.Render(pkg.Name, pkg.Version, update)
	}

	fmt.Print("\nDeseja tentar atualizar automaticamente os pacotes vulneráveis? (s/N): ")
	reader := bufio.NewReader(os.Stdin)
	resp, _ := reader.ReadString('\n')
	resp = strings.ToLower(strings.TrimSpace(resp))
	if resp != "s" && resp != "sim" {
		output.Info("Atualização cancelada")
		return
	}

	pkgFile := "package.json"
	data, err := os.ReadFile(pkgFile)
	if err != nil {
		fmt.Println("Erro ao ler package.json:", err)
		return
	}

	var pkgJSON map[string]interface{}
	if err := json.Unmarshal(data, &pkgJSON); err != nil {
		fmt.Println("Erro ao parsear package.json:", err)
		return
	}

	key := "overrides"
	if mgr == manager.YARN {
		key = "resolutions"
	}
	overrides, ok := pkgJSON[key].(map[string]interface{})
	if !ok {
		overrides = make(map[string]interface{})
		pkgJSON[key] = overrides
	}

	for _, pkg := range vulnPkgs {
		update := updates.Check(pkg.Name, pkg.Version)

		if update.Strategy == "update seguro" && update.Latest != "" && update.Latest != "desconhecida" {
			fmt.Printf("✅ Atualizando %s para %s...\n", pkg.Name, update.Latest)
			installPackage(mgr, pkg.Name, update.Latest)
		} else if update.Strategy != "update seguro" {
			fmt.Printf("⚠ %s → adicionando %s no %s\n", pkg.Name, update.Latest, key)
			overrides[pkg.Name] = update.Latest
		}
	}

	updatedData, err := json.MarshalIndent(pkgJSON, "", "  ")
	if err != nil {
		fmt.Println("Erro ao gerar package.json atualizado:", err)
		return
	}
	if err := os.WriteFile(pkgFile, updatedData, 0644); err != nil {
		fmt.Println("Erro ao salvar package.json:", err)
		return
	}

	fmt.Println("\nInstalando dependências...")
	var installCmd *exec.Cmd
	if mgr == manager.NPM {
		installCmd = exec.Command("npm", "install")
	} else {
		installCmd = exec.Command("yarn", "install")
	}
	installCmd.Stdout = os.Stdout
	installCmd.Stderr = os.Stderr
	if err := installCmd.Run(); err != nil {
		fmt.Println("Erro ao instalar dependências:", err)
		return
	}

	output.Info("Dependências atualizadas com sucesso!")
}

func isHelp(arg string) bool {
	arg = strings.ToLower(arg)
	return arg == "--help" || arg == "-h"
}

func normalizeSeverity(arg string) string {
	return strings.ToLower(strings.TrimSpace(arg))
}

func installPackage(mgr manager.Manager, pkgName, version string) {
	var cmd *exec.Cmd
	switch mgr {
	case manager.NPM:
		cmd = exec.Command("npm", "install", fmt.Sprintf("%s@%s", pkgName, version), "--force")
	case manager.YARN:
		cmd = exec.Command("yarn", "add", fmt.Sprintf("%s@%s", pkgName, version), "--force")
	default:
		output.Info("Gerenciador de pacotes não suportado")
		return
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Printf("❌ Falha ao atualizar %s: %v\n", pkgName, err)
	} else {
		fmt.Printf("✅ Atualizado %s para %s\n", pkgName, version)
	}
}
