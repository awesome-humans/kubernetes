# Every local and CI entry point (agents/checks.md). CI calls these recipes, never npm or go
# directly, so a check runs the same way on every machine. Run `just` to list them.

set shell := ["bash", "-euo", "pipefail", "-c"]

# List the recipes
default:
    @just --list

# Install the prose tools at the versions package-lock.json pins
install:
    npm ci

# Format Markdown, JSON, YAML, and Go
format:
    npm run format
    gofmt -w cmd internal

# Check formatting, lint, and spelling, for prose and Go together
check: format-check lint spell fmt-check vet

# Check that Prettier leaves Markdown, JSON, JSONC, and YAML unchanged
format-check:
    npm run format:check

# Lint Markdown with markdownlint, and audit the workflows with zizmor (needs uv)
lint:
    npm run lint
    uvx --with-requirements .github/requirements.txt zizmor .github/workflows

# Check spelling with cspell
spell:
    npm run spell

# Check Go formatting
fmt-check:
    #!/usr/bin/env bash
    set -euo pipefail
    # gofmt exits 0 even when it lists a file that needs formatting.
    unformatted="$(gofmt -l cmd internal)"
    if [ -n "$unformatted" ]; then
        printf 'Not formatted: run just format\n%s\n' "$unformatted" >&2
        exit 1
    fi

# Lint the checks with go vet and staticcheck, and check that go.mod is tidy
vet:
    go vet ./...
    go tool staticcheck ./...
    go mod tidy -diff

# Run the checks' own tests
test:
    go test ./...

# Validate every skill against the Agent Skills specification (needs skills-ref from .github/requirements.txt)
validate-skills:
    #!/usr/bin/env bash
    set -euo pipefail
    # An unmatched glob would otherwise loop once over the literal pattern, so the
    # empty-directory check below could never fire.
    shopt -s nullglob
    if ! command -v agentskills > /dev/null; then
        echo "agentskills isn't installed: run uv tool install skills-ref --with-requirements .github/requirements.txt" >&2
        exit 1
    fi
    status=0
    found=0
    for dir in skills/*/; do
        found=1
        if ! agentskills validate "$dir"; then
            status=1
        fi
    done
    if [ "$found" -eq 0 ]; then
        echo "No skill directories found under skills/" >&2
        status=1
    fi
    exit "$status"

# Check the metadata on every opinion, research topic, and template
validate-metadata:
    go tool checks validate-metadata

# Check the roster, and every source that opinions and templates cite against it
validate-sources:
    go tool checks validate-sources

# Check that README.md indexes every opinion and skill, in order
validate-readme-index:
    go tool checks validate-readme-index

# Draw the SVG diagrams in assets/diagrams/
export-diagrams:
    go tool checks export-diagrams

# Fail if the committed diagrams differ from what export-diagrams draws
check-diagrams: export-diagrams
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -n "$(git status --porcelain -- assets/diagrams)" ]; then
        git status --short -- assets/diagrams >&2
        echo "assets/diagrams/ is out of date: run just export-diagrams and commit the result" >&2
        exit 1
    fi

# Stage the /kubernetes/ pages of awesome-humans.net in <out>/kubernetes/
build-site out="build/site":
    go tool checks build-site "{{ out }}"

# Record the supported Kubernetes versions in .github/state/, from Kubernetes' own release data
snapshot-releases stable="https://dl.k8s.io/release/stable.txt" schedule="https://raw.githubusercontent.com/kubernetes/website/main/data/releases/schedule.yaml":
    #!/usr/bin/env bash
    set -euo pipefail
    downloads="$(mktemp -d)"
    trap 'rm -rf "$downloads"' EXIT
    # Download to files, because a failed download in a pipe would hand the parser an empty file.
    curl -fsSL --retry 3 --max-filesize 1048576 -o "$downloads/stable.txt" "{{ stable }}"
    curl -fsSL --retry 3 --max-filesize 1048576 -o "$downloads/schedule.yaml" "{{ schedule }}"
    go tool checks snapshot-releases "$downloads/stable.txt" "$downloads/schedule.yaml"

# Check every link in the repository with lychee, reusing results under a day old (needs lychee)
links max_cache_age="1d":
    lychee --config lychee.toml --no-progress --cache --max-cache-age "{{ max_cache_age }}" .

# Run every offline check CI runs. It redraws the diagrams, and fails until you commit any it changes
verify: check test validate-skills validate-metadata validate-sources validate-readme-index check-diagrams build-site
