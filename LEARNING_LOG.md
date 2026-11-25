# Learning Log

## 2026-11-25 Phase 0, Step 1: Check tools and start a local cluster
- What we built: A working toolchain (Docker 29.8.2, kubectl 1.37.2, Helm 4.3.2, Go 1.27.4, Python 3.14.7 via conda, Terraform 1.17.2, gcloud 594.0.1) and a single-node local Kubernetes cluster (Docker Desktop, kind mode, v1.36.1).
- Why it matters: Every later phase depends on these tools. kind mode was chosen over kubeadm mode because its network plugin (kindnet) enforces NetworkPolicies, which we need for default-deny in Phase 3.
- Commands I ran: `docker version`, `kubectl version --client`, `kubectl config current-context`, `kubectl config get-contexts`, `kubectl get nodes -o wide`, `kubectl get pods -A`, `brew install helm go`
- What broke and how I fixed it: kubectl failed with "connection refused on localhost:8080". Docker Desktop was not running and Kubernetes was not enabled, so there was no kubeconfig and kubectl fell back to its default address. Started Docker Desktop, enabled Kubernetes (kind, 1 node), and the `docker-desktop` context appeared.
- Interview angle: kubectl is just a REST client for the API server. "localhost:8080 refused" means no kubeconfig or wrong context, not a broken cluster. Checking tooling, context and version skew is the first thing an FDE does on a customer cluster.

## 2026-11-25 Phase 0, Step 2: Repo skeleton
- What we built: The `mini-assure/` folder layout, `.gitignore`, `Makefile`, this log, `README.md`, and a copy of `CLAUDE.md`.
- Why it matters: `.gitignore` keeps secrets and Terraform state out of Git from the first commit. Removing a leaked secret from Git history later is much harder than never committing it.
- Commands I ran: `make check-tools`, `git init -b main`, `git status`, `git add .`, `git commit`, `git check-ignore -v`
- What broke and how I fixed it: My first `.gitignore` idea was `*.json`, which is too broad: it would silently skip files we need, like the Grafana dashboard JSON in Phase 3. Switched to key-shaped patterns (`*key*.json`, `*credentials*.json`). Also committed before saving `.gitignore`, so the fix went in a second commit. Learned that when several `.gitignore` patterns match, the last one wins.
- Key lessons: A secret committed once stays in history; rotate it first, then clean history. Commit `.terraform.lock.hcl` (versions and checksums), ignore `.terraform/` (downloaded binaries).
- Interview angle: At a bank, a secret in Git history is a security incident, even if it is deleted in a later commit.

## 2026-11-25 Phase 1, Step 1: Python environment and dataset exploration
- What we built: A project `.venv` (separate from conda base), `ml/requirements.txt` with pinned versions (`datasets==5.2.0`, `pandas==3.1.1`), and `ml/explore_data.py`, which downloads `deepset/prompt-injections` and summarises it.
- Why it matters: You can't pick a model or a metric before you know the data. 546 train / 116 test rows, about 37% injections, lengths from 7 to 4545 characters, prompts in English and German. Labels encode someone's definition of "attack".
- Commands I ran: `python3 -m venv .venv`, `source .venv/bin/activate`, `which python`, `pip install -r ml/requirements.txt`, `python ml/explore_data.py`, `pip freeze`
- What broke and how I fixed it: VS Code could not find `.venv` because the workspace root was `Disseqt/`, not `mini-assure/`. Fixed with "Enter interpreter path". Long-term fix: open `mini-assure` as the workspace.
- Key lessons: A model that always says "normal" gets 62.8% accuracy here and catches zero attacks; on real traffic with 0.1% attacks it would get 99.9%. Accuracy rewards laziness on imbalanced data, so we use recall and precision. Pinning versions stops "works on my laptop, breaks in the container", e.g. a model saved with one scikit-learn version failing to load in another.
- Interview angle: If a bank says "our filter is 99% accurate", ask "what's its recall on attacks?"
