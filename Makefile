.PHONY: ui build serve test test-go hooks tools skill

GITLEAKS_VERSION ?= v8.30.1

ui:
	cd web && npm ci && npm run build

build: ui
	go build -tags ui -o jobwatch ./cmd/jobwatch

serve: build
	./jobwatch serve

# Fast loop: Go checks only.
test-go:
	go vet ./...
	go test -count=1 ./...

# Local contract: the same Go checks plus the frontend suite.
test: test-go
	cd web && npm test

# Build the lean jobwatch.skill release archive (SKILL.md, references,
# scripts and LICENSE; no evals).
skill:
	./scripts/package-skill.sh

# Local dev tools. gitleaks lands in the gitignored ./bin so the pre-commit
# hook can use it without changing the system PATH. The module still declares
# its original github.com/zricethezav path.
tools:
	@mkdir -p bin
	@if [ -x bin/gitleaks ]; then \
		echo "gitleaks already installed at bin/gitleaks"; \
	else \
		GOBIN="$(CURDIR)/bin" go install github.com/zricethezav/gitleaks/v8@$(GITLEAKS_VERSION) && \
		echo "installed bin/gitleaks"; \
	fi

# Opt in to the committed hooks (required once per clone).
hooks:
	git config core.hooksPath .githooks
	chmod +x .githooks/pre-commit .githooks/pre-push
	@echo "Git hooks installed from .githooks (bypass safely only with --no-verify; CI is the gate)."
