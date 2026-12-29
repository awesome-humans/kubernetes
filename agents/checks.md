# Checks: formatting, linting, scripts, links

## Formatting and linting

- Markdown follows GFM and markdownlint, configured in `.markdownlint-cli2.jsonc`. The configuration uses the defaults minus one rule that conflicts with the prose style, and records why.
- Spelling follows cspell, configured in `cspell.jsonc` with the `en-AU` dictionary from the `@cspell/dict-en-au` package, the `k8s` dictionary, and the repository's own word list in `cspell.words.txt`. The dictionaries cspell enables by default accept American spellings because API names use them, such as `Color`, so the configuration flags them in Markdown prose. Editors with a cspell extension read the same configuration.
- Run `just format` to format, and `just check` to check formatting, lint, and spelling together, for prose and Go. Each check also has its own recipe: `just format-check`, `just lint`, `just spell`, `just fmt-check`, and `just vet`. The prose recipes run the scripts in `package.json`, which use the versions pinned there. Don't run `npx prettier`, `npx markdownlint-cli2`, or `npx cspell` directly, because they resolve the latest version.
- `just lint` also audits the workflows for security problems with zizmor, configured in `.github/zizmor.yml`. It runs through `uvx` at the version `.github/requirements.txt` pins, so it needs uv. Without a GitHub token, zizmor skips its online audits and says so. CI passes `github.token` as `GH_TOKEN`.
- Run `just verify` before you open a pull request. It runs `just check`, the checks' own tests, the skills check, and every content check that CI runs, stages the site, and fails until you commit any diagram it redraws. See [README.md: Repository scripts](../README.md#repository-scripts).
- Prettier formats Markdown and the JSON, JSONC, and YAML configuration, and reads `.editorconfig`, so the formatter and your editor agree. `gofmt` formats Go. `.prettierignore` records one exception: `package-lock.json` is machine-written, and gating it on formatting would fail a build that nobody can fix by editing. TOML isn't formatted, because Prettier has no built-in TOML parser.

## Scripts

- The `justfile` is every local and CI entry point. Each check has a recipe, and CI calls the recipes, never `npm` or `go` directly. `just` with no arguments lists them.
- The content checks are one Go command, `cmd/checks`, with one subcommand per check. Run one from the repository root with `go tool checks <name>`. `go run` doesn't work for this, because it exits 1 whatever code the command exits with.
- Go is only what the checks are written in, so this repository has no Go opinions. The checks follow [Effective Go](https://go.dev/doc/effective_go), the rest of go.dev's documentation, and [Google's Go Style Guide](https://google.github.io/styleguide/go/).
- Add a check as a function in `internal/check`, or a package of its own when it writes files, and a subcommand in `cmd/checks/main.go`, not as an inline script in a workflow. Give it a recipe of the same name, and a step in the `Go checks` workflow.
- Keep the exit codes: 0 when clean, 1 for findings or a file it can't read or write, and 2 for unknown arguments or when not run from the repository root. CI and the skills read them.
- Test each check with table cases built from the failures it catches, such as a relative date or a duplicate roster ID, and run them with `just test`. A check reads the repository through an `fs.FS`, so a test passes an `fstest.MapFS` and writes nothing to disk.
- `just validate-skills` is the exception to the Go command. It runs skills-ref, the Agent Skills specification's reference validator, which `.github/requirements.txt` pins. It's published only to PyPI, so it has its own workflow, `Validate skills`.
- A missing directory fails every check that reads it, because a check that reads nothing would otherwise pass.
- An empty `opinions/`, `templates/`, or `skills/` is a finding, because this repository always has some of each. An empty `research/` is fine, because `resolve-research` deletes each topic it finishes. `build-site` stages no page for an empty directory, and leaves the finding to the validators.
- When you add or rename a subcommand, update the table in [README.md: Repository scripts](../README.md#repository-scripts) and the layout tree.
- `go.mod` pins the Go toolchain, the YAML parser, and staticcheck. Renovate bumps them.
- When a job fails because install-action doesn't support a tool's version, update install-action to a release whose manifest has that version, and never remove `fallback: none`.

## Template checks

The `Template checks` workflow runs these on every pull request, on each template as the default copy and as each house profile's:

- **`just validate-templates`** builds each kustomization, decodes every object strictly, and checks every Pod against the `restricted` Pod Security level. It knows the API as the Kubernetes packages in `cmd/template-checks/go.mod` define it, so it rejects a field that only a newer version has.
- **`just lint-templates`** runs kube-linter's default checks on the built templates. Exclude a check only in `cmd/kube-linter/config.yaml`, with a comment that gives the reason.
- **`just dry-run-templates`** starts an API server for each version in `.github/state/kubernetes-releases.json`, all at once, through [envtest](https://book.kubebuilder.io/reference/envtest). A warning, such as one about a deprecated API version, is a finding. No kubelet runs, so no Pod starts.

`just test-template-checks` tests the checks themselves. `just verify` runs all of these except the dry run, which downloads about 220 MB the first time and the archives' index on every run.

The `Template run` workflow runs **`just run-templates`** on a temporary kind cluster. It runs weekly, by hand, and on a pull request that changes `templates/`, `cmd/template-checks/`, `internal/`, the root `go.mod`, the workflow file, or the `justfile`. `internal/` and `go.mod` are there because `cmd/template-checks` builds against them. It runs only the default copy, without any profile's house regions. The template's image is a sample that can't be pulled, so `cmd/template-checks/running/` swaps in Kubernetes' test image, agnhost.

- **It shows** that the container starts as the template's user with a seccomp filter, a read-only root filesystem, a writable `/tmp`, the mounted Secret, and no API token. It also shows that the Service reaches the container from the `gateway` namespace, and not from another one.
- **It doesn't show** that a real app works with these settings, that the memory limit suits one, or that the egress rules block traffic.
- **It doesn't cover Kubernetes 1.38,** because kind 0.33.0 has no node image for it. It runs on 1.37, kind's default, and a newer kind release brings a newer image. **Review by 2027-03-31.**

Rules for changing them:

- **Keep the two modules apart from the root one, and from each other.** The root `go.mod` lists 7 modules, `cmd/template-checks` about 80, and `cmd/kube-linter` about 145, which would slow every other check down. kube-linter 0.8.3 also doesn't build against the Kubernetes packages that `cmd/template-checks` uses.
- **Never use a cluster that a check didn't start.** `dry-run-templates` turns off envtest's `USE_EXISTING_CLUSTER`, and `run-templates` gives kind a kubeconfig of its own. Both stop what they started, even after a failure.
- **When a new Kubernetes version fails the dry run because the index doesn't have it,** move `envtestCommit` in `cmd/template-checks/dryrun.go` to the controller-tools commit that adds it, once the version's archive is at least two weeks old. Until then, the dry run fails on every pull request whose snapshot in `.github/state/` lists the version. Don't move the pin early to pass it.
- **Renovate bumps the Go modules and the test image.** It doesn't bump `envtestCommit`, because it can't tell how old an archive is, or kind's node image, which comes with kind. It can't hold the test image to two weeks, so check its age in the pull request.
- **Kustomize stays at 5.8.2 until the Kubernetes packages move to 0.38.** Kustomize 5.8.3 needs a newer kube-openapi, which Kubernetes 0.37 doesn't build against. Two rules in `renovate.json` hold it there, so delete them with this one. **Review by 2027-03-31.**

## Release watch and harvest reminder

- **`Kubernetes release watch`** runs `just snapshot-releases` daily, and opens a pull request on `automation/kubernetes-release-watch` when `.github/state/kubernetes-releases.json` changes. Once `main` matches Kubernetes' data, the next run closes that pull request and deletes its branch. Never edit that file by hand. To rebuild it, run the recipe, which needs internet access.
  - `stable.txt` decides the latest version. `schedule.yaml` gives the end-of-life dates, but it lists a version before its release and can keep one after its end of life, so `internal/release` filters both out.
  - When a download fails or doesn't parse, the run fails and the snapshot stays as it was. To test broken data, pass the recipe two `file://` URLs.
- **`Harvest reminder`** calls `website`'s reusable workflow at 06:00 UTC on the 1st of each month. Renovate bumps its pin.

## Links

The `Markdown` workflow's `links` job runs `just links`, which checks links with `lychee.toml`, on every pull request and weekly. A broken link **blocks the pull request**, because a dead citation is a content defect. If a third-party host is down, re-run the job after it recovers. Never merge past a failed link check.
