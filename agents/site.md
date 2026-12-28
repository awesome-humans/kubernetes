# Site

- **The pages are generated.** `just build-site` builds the `/kubernetes/` pages of awesome-humans.net from `README.md` (up to Repository layout), `opinions/`, `research/`, `templates/`, `skills/`, `AWESOME-HUMANS.md`, and `HOUSE-OPINIONS.md`. Edit those files, never a staged page.
- **It stages only `<out>/kubernetes/`,** as the [awesome-humans/website staging contract](https://github.com/awesome-humans/website#staging-contract) defines, with `nav.json`, `sources.json` exported from the roster, and this ecosystem's own `llms.txt`. The website repository adds the pages that every ecosystem shares, and builds and deploys the site.
- **A failed run changes nothing.** `build-site` renders every page first, and writes only when it has no findings, through a temporary directory beside `<out>/kubernetes/`.
- **A part that doesn't exist yet gets no page.** The same goes for an empty one. Its navigation section and its links in `llms.txt` are left out too, so the site can be staged at every phase of [PLAN.md](../PLAN.md).
- **House opinions stay in the pages as house blocks,** and the site shows a profile's only to a reader who chooses it in the header.
- **Agents read raw copies,** so an agent that can fetch only the site can read every file:
  - `raw/none/` has a copy of each opinion, template, and skill, the roster, `HOUSE-OPINIONS.md`, `AGENTS.md`, and each file under `agents/`. `llms.txt` links them. The opinions and templates there have no house opinions.
  - `raw/<profile>/` has a copy of each opinion and template that holds that profile's house opinions, with only those. `llms-<profile>.txt` links them.
  - Each copy of an opinion has a citation-free copy beside it, `<name>.citation-free.md.txt`, for an agent that applies the rules, such as `follow-opinions` or `review-project`. The llms files list those copies under the opinions, and the cited copies under Cited Kubernetes opinions, for research.
  - A link in a copy goes to another copy, or to the file's page on the site, and to GitHub only when the site has neither.
- **The navigation needs no entry of its own.** The opinions follow [README.md: Scope](../README.md#scope), and the skills follow README.md's Maintenance via skills table.
- **Two workflows hand the site to `awesome-humans/website`.** Both run only in the awesome-humans organisation, so a private copy of this repository skips them.
  - **`Site preview`** calls its reusable `build.yml` and `deploy.yml` with the pull request's head commit, for a full-site preview at `pr-kubernetes-<number>`. Its build fails a pull request on any link or anchor the site can't resolve.
  - **`Site dispatch`** tells `website` to rebuild and deploy awesome-humans.net when `main` changes, through its reusable `dispatch.yml`. The same dispatch runs `website`'s `Skills drift` check.

`website` lists Kubernetes as `soon` until phase 6 of [PLAN.md](../PLAN.md). Until then, only a preview has the `/kubernetes/` pages, `llms.txt`, and the raw copies, and a rebuild of the live site leaves them out. **Review by 2027-03-31.**
