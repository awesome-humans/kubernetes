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

# Lint and test the template checks, which have Go modules of their own
test-template-checks:
    #!/usr/bin/env bash
    set -euo pipefail
    staticcheck="$(go tool -n staticcheck)"
    cd cmd/template-checks
    go vet ./...
    "$staticcheck" ./...
    go mod tidy -diff
    go test ./...
    cd ../kube-linter
    go mod tidy -diff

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

# Check that every template builds, decodes strictly, and meets the restricted Pod Security level
validate-templates:
    go -C cmd/template-checks tool template-checks validate-templates "$PWD"

# Lint every template with kube-linter, after checking that kube-linter rejects a broken manifest
lint-templates:
    #!/usr/bin/env bash
    set -euo pipefail
    lint() {
        go -C cmd/kube-linter tool kube-linter lint --config "$PWD/cmd/kube-linter/config.yaml" --fail-if-no-objects-found "$1"
    }
    if broken="$(lint "$PWD/cmd/kube-linter/testdata/broken.yaml" 2>&1)" || [[ "$broken" != *"check: dangling-service,"* ]]; then
        printf 'kube-linter should reject cmd/kube-linter/testdata/broken.yaml for its selector, but it said:\n%s\n' "$broken" >&2
        exit 1
    fi
    go -C cmd/template-checks tool template-checks render-templates "$PWD" "$PWD/build/templates"
    lint "$PWD/build/templates"

# Dry-run every template on each supported Kubernetes version's API server, after checking that a server rejects broken manifests (downloads the servers)
dry-run-templates:
    go -C cmd/template-checks tool template-checks dry-run-templates "$PWD" "$PWD/build/envtest"
    ENVTEST_BINARIES="$PWD/build/envtest" go -C cmd/template-checks test -count=1 -run '^TestDryRun' .

# Run the Deployment template on a temporary kind cluster, and delete the cluster (needs Docker)
run-templates:
    #!/usr/bin/env bash
    set -euo pipefail
    name="run-templates-$$-$RANDOM"
    scratch="$(mktemp -d)"
    # The cluster has a kubeconfig of its own, so kind never touches the current context.
    kind() { go -C cmd/template-checks tool kind "$@" --name "$name" --kubeconfig "$scratch/kubeconfig"; }
    # The node image has a kubectl that matches its version.
    k() { docker exec -i "$name-control-plane" kubectl --kubeconfig /etc/kubernetes/admin.conf "$@"; }
    trap 'kind delete cluster || true; rm -rf "$scratch"' EXIT

    # A root filesystem that a user can't write to can still be mounted read-write, so this reads
    # the mount options of / from /proc/mounts instead of trying a write.
    read_only_root='grep -Eq "^[^ ]+ / [^ ]+ ro[, ]"'
    if ! echo 'overlay / overlay ro,relatime 0 0' | sh -c "$read_only_root" ||
        echo 'overlay / overlay rw,relatime,errors=remount-ro 0 0' | sh -c "$read_only_root"; then
        echo "The root filesystem check can't tell a read-only mount from a read-write one" >&2
        exit 1
    fi

    # Run only the default copy: the files under templates/ hold every profile's house regions.
    go -C cmd/template-checks tool template-checks render-templates "$PWD" "$scratch/templates"
    mkdir "$scratch/running"
    cp cmd/template-checks/running/kustomization.yaml "$scratch/running/"
    cp "$scratch/templates/none/templates/deployment/manifest.yaml" "$scratch/running/template.yaml"
    go -C cmd/template-checks tool kustomize build "$scratch/running" > "$scratch/web.yaml"
    # Without --image, kind uses the node image that its own release pins by digest.
    kind create cluster --wait 3m
    k version

    k create namespace gateway
    k create namespace web
    k label namespace web pod-security.kubernetes.io/enforce=restricted
    k -n web create secret generic web-database --from-literal=password=sample
    k apply -f - < "$scratch/web.yaml"
    if ! k -n web rollout status deployment/web --timeout=3m; then
        k -n web describe pods >&2
        exit 1
    fi

    echo "Checking the running container"
    k -n web exec -i deployment/web -- sh -eu <<'SCRIPT'
    fail() { echo "$1" >&2; exit 1; }
    [ "$(id -u):$(id -g)" = 10001:10001 ] || fail "It runs as $(id)"
    grep -Eq '^Seccomp:[[:space:]]+2$' /proc/self/status || fail "It has no seccomp filter"
    touch /tmp/probe || fail "/tmp isn't writable"
    [ -r /etc/web/database/password ] || fail "It can't read the mounted Secret"
    [ ! -e /var/run/secrets/kubernetes.io/serviceaccount ] || fail "It has an API token"
    SCRIPT

    mounts="$(k -n web exec deployment/web -- cat /proc/mounts)"
    if ! sh -c "$read_only_root" <<< "$mounts"; then
        printf "The root filesystem isn't mounted read-only:\n%s\n" "$mounts" >&2
        exit 1
    fi

    echo "Checking who can reach the Service"
    image="$(k -n web get deployment web -o 'jsonpath={.spec.template.spec.containers[0].image}')"
    for namespace in gateway default; do
        k -n "$namespace" run probe --image="$image" --restart=Never -- connect web.web.svc.cluster.local:80 --timeout=10s
    done
    k -n gateway wait pod/probe --for='jsonpath={.status.phase}=Succeeded' --timeout=1m
    k -n default wait pod/probe --for='jsonpath={.status.phase}=Failed' --timeout=1m
    if ! k -n default logs probe | grep -q TIMEOUT; then
        echo "The NetworkPolicy should make a connection from another namespace time out" >&2
        exit 1
    fi
    echo "The template runs, and its NetworkPolicy lets in only the gateway namespace."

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
verify: check test test-template-checks validate-skills validate-metadata validate-sources validate-readme-index validate-templates lint-templates check-diagrams build-site
