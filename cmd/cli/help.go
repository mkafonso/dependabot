package cli

import "fmt"

const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	cyan   = "\033[36m"
	yellow = "\033[33m"
	red    = "\033[31m"
	green  = "\033[32m"
	gray   = "\033[90m"
)

func printHelp() {
	fmt.Println()

	fmt.Println(bold + cyan + "dependabot — Assistente local de vulnerabilidades" + reset)
	fmt.Println()

	fmt.Println(bold + "DESCRIÇÃO" + reset)
	fmt.Println("  Analisa dependências do projeto usando lockfiles do npm ou yarn,")
	fmt.Println("  filtra vulnerabilidades por severidade e sugere possíveis atualizações.")
	fmt.Println()

	fmt.Println(bold + "USO" + reset)
	fmt.Println("  " + green + "dependabot <severidade>" + reset)
	fmt.Println()

	fmt.Println(bold + "SEVERIDADE" + reset)
	fmt.Println("  low        Vulnerabilidades de baixo impacto")
	fmt.Println("  moderate   Impacto moderado")
	fmt.Println("  " + yellow + "high       Alto impacto (recomendado)" + reset)
	fmt.Println("  " + red + "critical   Impacto crítico (prioridade máxima)" + reset)
	fmt.Println()

	fmt.Println(bold + "EXEMPLOS" + reset)
	fmt.Println("  dependabot high")
	fmt.Println("  dependabot critical")
	fmt.Println()

	fmt.Println(bold + "COMPORTAMENTO" + reset)
	fmt.Println("  • Detecta automaticamente npm ou yarn via lockfile")
	fmt.Println("  • Executa auditoria de dependências")
	fmt.Println("  • Lista pacotes vulneráveis")
	fmt.Println("  • Sugere estratégias de atualização")
	fmt.Println()

	fmt.Println(bold + "FLAGS" + reset)
	fmt.Println("  --help, -h     Exibe esta ajuda")

	fmt.Println()
	fmt.Println(gray + "Tip: use 'high' ou 'critical' em pipelines CI/CD." + reset)
	fmt.Println()
}
