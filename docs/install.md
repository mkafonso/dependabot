# Instalação / Build do dependabot

## macOS / Linux

Build local:

```bash
go build -o dependabot ./cmd/dependabot
```

Instalar globalmente:

```bash
go install ./cmd/dependabot
```

Se necessário, adicione ao PATH:

```bash
export PATH=$PATH:$HOME/go/bin
```

## Windows (PowerShell)

Build local:

```bash
go build -o dependabot.exe ./cmd/dependabot
```

Instalar globalmente:

```bash
go install ./cmd/dependabot
```

Próximos passos no Windows...

- Ainda não sei. Vou pesquisar depois 👻
