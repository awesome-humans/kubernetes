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
- A directory that exists but is empty is a finding, except `research/`. `build-site` stages no page for a missing or empty one.
- Until `opinions/` and `templates/` exist, the checks pass without them. They pass without `skills/` too, but `just validate-skills` doesn't. Phase 6 of [PLAN.md](../PLAN.md) makes a missing directory fail. **Review by 2027-03-31.**
- When you add or rename a subcommand, update the table in [README.md: Repository scripts](../README.md#repository-scripts) and the layout tree.
- `go.mod` pins the Go toolchain, the YAML parser, and staticcheck. Renovate bumps them.

## Release watch and harvest reminder

- **`Kubernetes release watch`** runs `just snapshot-releases` daily, and opens a pull request on `automation/kubernetes-release-watch` when `.github/state/kubernetes-releases.json` changes. Once `main` matches Kubernetes' data, the next run closes that pull request and deletes its branch. Never edit that file by hand. To rebuild it, run the recipe, which needs internet access.
  - `stable.txt` decides the latest version. `schedule.yaml` gives the end-of-life dates, but it lists a version before its release and can keep one after its end of life, so `internal/release` filters both out.
  - When a download fails or doesn't parse, the run fails and the snapshot stays as it was. To test broken data, pass the recipe two `file://` URLs.
- **`Harvest reminder`** calls `website`'s reusable workflow. Renovate bumps its pin.
  - It runs only by hand until phase 6 of [PLAN.md](../PLAN.md) schedules it monthly. **Review by 2027-03-31.**

## Links

The `Markdown` workflow's `links` job runs `just links`, which checks links with `lychee.toml`, on every pull request and weekly. A broken link **blocks the pull request**, because a dead citation is a content defect. If a third-party host is down, re-run the job after it recovers. Never merge past a failed link check.
