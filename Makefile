# One place for project commands. We add targets as each phase needs them.

# These targets are commands, not files, so make should always run them.
.PHONY: help check-tools

# The first target is the default, so plain `make` prints help.
help:
	@echo "Available targets:"
	@echo "  make check-tools   Show versions of every tool the project needs"

# Phase 0, Step 1 as a repeatable command.
# The leading @ hides the command itself and prints only its output.
# `|| true` keeps going if one tool is missing, so you see the full picture.
check-tools:
	@docker version --format 'docker   client {{.Client.Version}}, server {{.Server.Version}}' || true
	@kubectl version --client 2>/dev/null | head -1 || true
	@echo "context  $$(kubectl config current-context 2>/dev/null || echo 'none')"
	@echo "helm     $$(helm version --short 2>/dev/null || echo 'missing')"
	@go version || true
	@python3 --version || true
	@terraform version | head -1 || true
	@gcloud version 2>/dev/null | head -1 || true
