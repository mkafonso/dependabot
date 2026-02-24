BINARY_NAME=dependabot
CMD_PATH=./cmd/dependabot

build:
	go build -o $(BINARY_NAME) $(CMD_PATH)

install:
	go install $(CMD_PATH)

setup-path:
	@echo "Configurando PATH..."
	@if [ -n "$$ZSH_VERSION" ]; then \
		echo 'export PATH="$$HOME/go/bin:$$PATH"' >> $$HOME/.zshrc; \
		echo "PATH adicionado ao ~/.zshrc"; \
	elif [ -n "$$BASH_VERSION" ]; then \
		echo 'export PATH="$$HOME/go/bin:$$PATH"' >> $$HOME/.bashrc; \
		echo "PATH adicionado ao ~/.bashrc"; \
	else \
		echo "Shell não detectado. Adicione manualmente: export PATH=\"$$HOME/go/bin:$$PATH\""; \
	fi

all: build install setup-path
	@echo "\n✅ Build concluído"
	@echo "✅ CLI instalada"
	@echo "Reabra o terminal ou rode: source ~/.zshrc"
