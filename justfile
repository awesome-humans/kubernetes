# Every local and CI entry point (agents/checks.md). CI calls these recipes, never npm directly,
# so a check runs the same way on every machine. Run `just` to list them.

set shell := ["bash", "-euo", "pipefail", "-c"]

# List the recipes
default:
    @just --list

# Install the prose tools at the versions package-lock.json pins
install:
    npm ci

# Format Markdown, JSON, and YAML
format:
    npm run format

# Check formatting, lint, and spelling together
check: format-check lint spell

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

# Check every link in the repository with lychee, reusing results under a day old (needs lychee)
links max_cache_age="1d":
    lychee --config lychee.toml --no-progress --cache --max-cache-age "{{ max_cache_age }}" .

# Run every offline check CI runs
verify: check
