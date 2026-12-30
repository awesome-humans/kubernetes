# Awesome humans

These are the vetted sources behind every opinion in this repository. An opinion can use content only if it traces to a source listed here, or cites a reserved `house:<profile>` ID described below.

To propose a source, [suggest it for vetting](https://github.com/awesome-humans/website/issues/new?template=suggest-source.yml&ecosystem=Kubernetes). If you're a listed source and don't want your work cited, [ask to opt out](https://github.com/awesome-humans/website/issues/new?template=opt-out.yml). For how both work, see [Want in or out?](https://awesome-humans.net/want-in-or-out/)

## Admission criteria

Every awesome-humans ecosystem admits a source by the same rules, in [awesome-humans/website: Admission criteria](https://github.com/awesome-humans/website/blob/main/pages/conventions/admission-criteria.md). Read it before you vet a source or cite one. It defines the track record a source needs, the reserved `house:` prefix, the `**Discovery-only.**` and `**Corroborate.**` markings, and the references an opinion can link without vetting. This roster applies them this way:

- **Independence:** `brian-grant`, `john-howard`, `kostis-kapelonis`, and `learnkube` each record a usage limit under [Source notes](#source-notes). `rory-mccune` records a conflict, where an opinion might recommend a product that their employer sells.
- **Dormancy:** Only writing about Kubernetes counts. `christophe-tafani-dereeper`, `colin-breck`, `matt-farina`, and `robert-melcher` still publish, but on other subjects, so they're on the watch list.

### How the roster is organised

- **IDs:** Each source has a stable `id`, which `sources:` metadata uses.
- **Order:** Rows in every roster table, and the sections under [Source notes](#source-notes), are sorted by `id`. Insert a new source in order.
- **Tables:** A row holds only what identifies a source: its ID, its kind, where to read it, what it covers, and how far back it goes.
- **Kind:** `person` or `publication`. A newsletter or link blog that one person writes is still a `publication`. A person's Source link text starts with their name, as in `Rory McCune: Raesene's Ramblings`, because the site takes the name from it.
- **Notes:** The evidence behind a row goes in its notes section, in the shape [Source notes](#source-notes) describes, one sentence per line. Rows stay short, and a reworded sentence shows in a diff as that one sentence.
- **Decision log:** Entries run newest first, so add each one at the top, under the header row. Each entry gives the decision and the fact behind it. The evidence is in the source's notes and the pull request. It's the only table Prettier doesn't align: `<!-- prettier-ignore -->` stops one long Detail cell from realigning every row.

## Citable: quotable in opinions and templates

Every source here meets all four criteria. The `Since` column shows the length of each record, and any independence concern, conflict of interest, or usage limit is in the source's section under [Source notes](#source-notes).

The table lists 10 sources: 7 people and 3 publications.

| id                 | Kind        | Source                                                                                                                                   | Focus                                                                      | Since |
| ------------------ | ----------- | ---------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- | ----- |
| `brian-grant`      | person      | [Brian Grant](https://medium.com/@bgrant0607)                                                                                            | Configuration as data, Kustomize, Helm, the Kubernetes resource model      | 2024  |
| `denis-germain`    | person      | [Denis Germain: Zwindler's Reflection](https://blog.zwindler.fr/en/)                                                                     | Running clusters: admission policy, Cilium and Flannel, upgrades           | 2017  |
| `john-howard`      | person      | [John Howard: howardjohn's blog](https://blog.howardjohn.info/)                                                                          | NetworkPolicy, Gateway API, mTLS, Helm techniques, keyless provider access | 2021  |
| `kostis-kapelonis` | person      | [Kostis Kapelonis: posts on the Octopus blog](https://octopus.com/blog/authors/kostis-kapelonis/1/)                                      | GitOps, Argo CD, promotion between environments, manifest previews         | 2020  |
| `kubernetes-blog`  | publication | [Kubernetes Blog](https://kubernetes.io/blog/)                                                                                           | Release features, removals, and design explained by contributors           | 2015  |
| `kubernetes-docs`  | publication | [Kubernetes documentation](https://kubernetes.io/docs/)                                                                                  | Official documentation: concepts, tasks, API reference, good practices     | 2016  |
| `learnkube`        | publication | [LearnKube](https://learnkube.com/blog), formerly Learnk8s                                                                               | Resources, graceful shutdown, packet flow, RBAC, manifest validation       | 2018  |
| `linux-notes`      | person      | [Evgheni: The Linux Notes](https://thelinuxnotes.com/)                                                                                   | etcd and control plane recovery, Longhorn, volume snapshots                | 2022  |
| `robert-wimmer`    | person      | [Robert Wimmer: TauCeti blog](https://www.tauceti.blog/)                                                                                 | Upgrade notes for each minor version, self-managed clusters                | 2018  |
| `rory-mccune`      | person      | [Rory McCune: Raesene's Ramblings](https://raesene.github.io/) and posts on [Datadog Security Labs](https://securitylabs.datadoghq.com/) | Cluster and workload security, RBAC, authentication, network policy        | 2016  |

## Watch list: track record still forming, or previously strong but now dormant

A watch-list source is never cited. `just validate-sources` rejects a watch-list ID in any `sources:` list, however good the back catalogue. Use these sources for discovery and cross-checking: follow a claim you find here to a citable source, and cite that. `vet-source` re-evaluates them when a blocker might have cleared.

| id                           | Kind   | Source                                                                                                                             | Focus                                                  | Since |
| ---------------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------ | ----- |
| `christophe-tafani-dereeper` | person | [Christophe Tafani-Dereeper](https://christophetd.fr/), with posts on [Datadog Security Labs](https://securitylabs.datadoghq.com/) | Cloud identities for Pods, attacks on managed clusters | 2020  |
| `colin-breck`                | person | [Colin Breck](https://blog.colinbreck.com/)                                                                                        | Liveness, readiness, and startup probes                | 2018  |
| `matt-farina`                | person | [Matt Farina: Code Engineered](https://codeengineered.com/)                                                                        | Helm, from a maintainer                                | 2016  |
| `robert-melcher`             | person | [Robert Melcher: merox](https://merox.dev/blog/)                                                                                   | Backup and restore: Longhorn volumes, offsite copies   | 2024  |
| `yurii-rochniak`             | person | [Yurii Rochniak: YR's Blog](https://grem1.in/)                                                                                     | Testing Helm charts in CI                              | 2019  |

## Named references

The [admission criteria](https://github.com/awesome-humans/website/blob/main/pages/conventions/admission-criteria.md#reserved-ids-markings-and-references) define a reference and the rules for citing one. They also define a reference fact, which a reference supports without a roster source. For a choice or a judgement, a reference only corroborates a roster source. A reference never appears in `sources:`. A tool's own material already qualifies when an opinion names it, such as the documentation for Helm, Kustomize, or Argo CD, so it isn't listed here. The same goes for an API that Kubernetes doesn't build in, such as Gateway API. This roster also names:

- **[kubernetes/enhancements](https://github.com/kubernetes/enhancements):** The Kubernetes Enhancement Proposal (KEP) for a feature an opinion names, for how the feature behaves and which stage it's at, not whether to use it. Link its page on [kubernetes.dev](https://www.kubernetes.dev/resources/keps/), such as `https://www.kubernetes.dev/resources/keps/753/`.
- **[kubernetes/kubernetes](https://github.com/kubernetes/kubernetes):** The changelog, issue, or pull request for a change an opinion names, for when it shipped or what still blocks it. An issue that records a CVE also qualifies, for what's affected and which version fixes it.

The repository behind `kubernetes-docs` and `kubernetes-blog`, `kubernetes/website`, isn't a reference. Cite the published page as one of those sources.

## Opted out

A source moves here when its author asks to stop being cited. Its row keeps the same five columns, and its section under [Source notes](#source-notes) goes. The ID stays reserved, so a later suggestion of the source is turned away, and `just validate-sources` rejects it in any `sources:` list. An opt-out from any awesome-humans ecosystem covers this one too, so `vet-source` reads every other ecosystem's Opted out section before admitting anyone. Opting back in is a suggestion like any other, and the source leaves this section only on admission. For the policy, see [Want in or out?](https://awesome-humans.net/want-in-or-out/)

No source has opted out.

## Source notes

Each section holds the evidence behind a row: the track record, what a citation can rest on, and any conflict to declare. Each source has at most one section, sorted by ID. A source with nothing to record has none.

Write each section in this shape:

1. **Verdict:** Open with the verdict in a line or two. For a watch-listed source, say what blocks it. A short note stops here.
2. **Labelled bullets:** A longer note continues with one `**Label:**` bullet per criterion or rule that has something to record, in this order, leaving out empty labels:
   1. **Scope**
   2. **Longevity** or **Dormancy**
   3. **Depth**
   4. **Accuracy**
   5. **Authorship**
   6. **Independence**
   7. **Conflict of interest**
   8. **Cite** for a citable source, or **Use** for a watch-listed one
   9. **Re-evaluate**
3. **One sentence per line:** Put each sentence on its own line, indented under its bullet, so a reworded sentence shows in a diff as that one sentence.

The check reads markings from the whole section, heading included, so `**Discovery-only.**` or `**Corroborate.**` in either place marks the source.

### `brian-grant`: Citable

Citable on how Kubernetes configuration works, with a vendor limit: Brian Grant's company sells a competing approach.

- **Longevity:** Posts since [2024-06-30](https://web.archive.org/web/20240907051805/https://medium.com/@bgrant0607), with the latest from 2026-12-22.
- **Depth:** ["Kubernetes configuration transformation orchestrators"](https://itnext.io/kubernetes-configuration-transformation-orchestrators-b998809eda17) compares how Kustomize, kpt, and an installer run their pipelines.
  ["Managing variant drift with generic Helm templates"](https://itnext.io/managing-variant-drift-with-generic-helm-templates-f7b8433dd0b8) says what a generic chart gains over plain manifests, and what it doesn't.
- **Authorship:** The Medium profile gives the writer as the "Original lead architect of Kubernetes and its declarative model".
- **Independence:** Several posts end by recommending ConfigHub, which manages configuration as data, and argue for alternatives to Helm.
- **Cite:** For how Kustomize, Helm, and the resource model work, and where each one fails.
  Never cite it on adopting ConfigHub, or alone on choosing against Helm or Kustomize.
  ITNEXT refuses automated fetches, so check a quote against the [Medium feed](https://medium.com/feed/@bgrant0607), which holds the latest ten posts.

### `christophe-tafani-dereeper`: Watch list

Dormant on Kubernetes: the latest post about it is from [2025-03-25](https://securitylabs.datadoghq.com/articles/ingress-nightmare-vulnerabilities-overview-and-remediation/).

- **Dormancy:** Kubernetes posts since [2020-03-30](https://blog.christophetd.fr/using-k3s-for-command-and-control-on-compromised-linux-hosts/), and the [EKS Pod Identity post](https://securitylabs.datadoghq.com/articles/eks-pod-identity-deep-dive/) was last updated on 2025-06-18.
  The writer is active, with a post from 2026-12-04, but on supply-chain attacks, cloud security, and cryptography.
  A [2026-03-24 post](https://securitylabs.datadoghq.com/articles/litellm-compromised-pypi-teampcp-supply-chain-campaign/) mentions Kubernetes only as one target of a compromised Python package.
- **Depth:** ["Attacking and securing cloud identities in managed Kubernetes part 1"](https://securitylabs.datadoghq.com/articles/amazon-eks-attacking-securing-cloud-identities/) follows a stolen node credential to a Pod's AWS role, and recommends workload identity over long-lived keys.
  ["Stop worrying about 'allowPrivilegeEscalation'"](https://blog.christophetd.fr/stop-worrying-about-allowprivilegeescalation/) tests what the setting blocks, down to the kernel flag.
- **Accuracy:** The cloud identities post lists its updates with dates, including a corrected diagram.
- **Independence:** Works at Datadog, as `rory-mccune` does, and Rory McCune reviewed both posts under Depth, so neither source is independent of the other.
- **Conflict of interest:** Datadog sells security monitoring, and the 2025-03-25 post has a section on its products.
- **Use:** For how an attacker moves between a Pod and a cloud account.
  Cite `rory-mccune` on attacks, or `john-howard` on choosing workload identity over a cloud or AI provider's stored, long-lived API key or access key, with the second source that its note requires.
- **Re-evaluate:** On a new Kubernetes post.
  If the source is admitted, never cite it alone on adopting a Datadog product.

### `colin-breck`: Watch list

Dormant on Kubernetes: four posts on probes, the last from 2020-11-01.

- **Dormancy:** The blog is active, with a post from 2026-12-21, but on other subjects.
- **Depth:** The probe posts reason carefully about when a [liveness probe](https://blog.colinbreck.com/kubernetes-liveness-and-readiness-probes-how-to-avoid-shooting-yourself-in-the-foot/) causes the outage it should prevent.
- **Use:** For the failure cases to look for when writing about probes.
  Cite `kubernetes-docs` or `learnkube`.
- **Re-evaluate:** On a new Kubernetes post.

### `denis-germain`: Citable

Citable on running clusters, from a platform engineer who writes up their own incidents.

- **Longevity:** Kubernetes writing since [2017-06-07](https://blog.zwindler.fr/2017/06/07/installer-cluster-kubernetes-vm-centos/), with posts every year and the latest from 2026-12-04.
- **Depth:** ["Kyverno killed my API Server. Again."](https://blog.zwindler.fr/en/2026/02/26/kyverno-killed-my-api-server.-again./) traces an outage to an admission webhook that fails closed, and fixes it with `matchConditions`.
- **Accuracy:** The [Flannel post](https://blog.zwindler.fr/en/2026/03/15/flannel-and-networkpolicies-how-to-add-support-with-cilium-in-cni-chaining-mode/) carries a marked correction.
  The Kyverno post skips a minor version during an upgrade, which the version skew policy forbids, and presents it as a shortcut.
- **Authorship:** Posts are written in French first, and most recent ones have an English version.
  The [AI manifesto](https://blog.zwindler.fr/en/ai-manifesto/) says a person writes and reviews everything, and that a model sometimes helps to translate.
- **Cite:** The English version where there is one.

### `john-howard`: Citable

Citable on Kubernetes networking, on Helm technique, and on choosing workload identity over a cloud or AI provider's stored API key or access key, with a limit on service meshes and gateways.

- **Longevity:** Posts since 2021-03-06, and steadily since [2022-12-19](https://blog.howardjohn.info/posts/operators/), with the latest from 2026-12-02.
- **Depth:** ["NetworkPolicy: the wrong solution to the right problem"](https://blog.howardjohn.info/posts/netpol-api/) shows how a policy written for Pods is enforced on IP addresses, and when that goes wrong.
  ["Advanced Helm Techniques"](https://blog.howardjohn.info/posts/advanced-helm/) works through merging profiles and values.
  ["Keyless LLM access with Agentgateway"](https://blog.howardjohn.info/posts/keyless-llm-gateway/) replaces a gateway's long-lived provider keys with workload identity, using projected service account tokens on Kubernetes.
- **Independence:** Works at Solo.io, which sells service mesh and gateway products, on Istio and Agentgateway.
  The post on LLM access is about Agentgateway, the employer's gateway, and part of its setup needs the paid edition.
- **Cite:** For how networking and charts work, and for choosing workload identity over a cloud or AI provider's stored, long-lived API key or access key.
  Never cite it alone on that choice: another citable source must support the reason for it, that a short-lived credential is safer than a long-lived one.
  The other source doesn't have to recommend workload identity, so [`kubernetes-docs` on credential lifetimes](https://kubernetes.io/docs/tasks/administer-cluster/securing-a-cluster/#rotate-infrastructure-credentials-frequently) is enough, but a page on how tokens work isn't.
  The post on LLM access supports only that choice: never cite it on replacing any other stored credential, or on choosing a gateway.
  Never cite it on adopting a service mesh, Istio, or Agentgateway, or alone against NetworkPolicy.

### `kostis-kapelonis`: Citable

Citable on GitOps practice, with a vendor limit.

- **Longevity:** Kubernetes posts since [2020-12-22](https://octopus.com/blog/helm-deployment-environments), with the latest from 2026-11-06.
  The posts first written at Codefresh are now on the Octopus blog.
- **Depth:** ["Stop Using Branches For Deploying To Different GitOps Environments"](https://octopus.com/blog/stop-using-branches-deploying-different-gitops-environments) works through why merging between environment branches fails.
  ["How To Preview And Diff Your Argo CD Deployments"](https://octopus.com/blog/argo-cd-preview-diff) shows why a pull request should show the rendered manifests.
  ["Kubernetes Deployment Anti-patterns"](https://octopus.com/blog/kubernetes-antipatterns-3) covers health probes, and argues for Helm over Kustomize because Helm tracks a release in the cluster.
- **Independence:** A developer advocate at Octopus Deploy, which sells a deployment product, and a member of the Argo team.
  Some posts pitch the employer's product, such as ["GitOps With Octopus And Argo CD"](https://octopus.com/blog/argocd-and-octopus).
- **Cite:** For how to structure repositories, environments, and promotion, how to preview a change, and the deployment mistakes in the anti-patterns series.
  Never cite it on adopting Octopus, Codefresh, Argo CD, or Argo Rollouts.

### `kubernetes-blog`: Citable

The project's own blog, reviewed by its editors, with a post every year since 2015.

- **Longevity:** Since [2015-03-20](https://kubernetes.io/blog/2015/03/welcome-to-kubernetes-blog/), with the latest from 2026-12-23.
- **Depth:** ["Beyond CPU Utilization"](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/) measures two loads that look the same in `kubectl top` and differ in CPU pressure.
- **Accuracy:** A banner marks every article over a year old as possibly outdated.
- **Independence:** Anyone can submit a post, and vendors do.
  The [guidelines](https://kubernetes.io/docs/contribute/blog/guidelines/) refuse vendor pitches, and ask writers to disclose a conflict.
- **Cite:** A feature post for the version it names, and check an older one against `kubernetes-docs`.
  Check the byline of a guest post before citing it on a choice of tool.

### `kubernetes-docs`: Citable

The official documentation, and the first source for how Kubernetes behaves.

- **Longevity:** In its own repository since 2016-02, and revised with every release.
- **Accuracy:** Every page shows its last change, which isn't a review date.
  The [etcd page](https://kubernetes.io/docs/tasks/administer-cluster/configure-upgrade-etcd/) had its restore steps corrected on 2026-10-27.
- **Independence:** The [content guide](https://kubernetes.io/docs/contribute/style/content-guide/) admits third-party software only where Kubernetes needs it, so the docs rarely compare tools.
- **Cite:** The page for the topic, never the home page.
  It has no page on GitOps, or on checking manifests in CI.

### `learnkube`: Citable

Citable on how Kubernetes behaves under load, with a limit on sponsored work.

- **Longevity:** Articles since 2018-02-12, with the latest from 2026-10-06.
  Nothing new appeared between 2022-06-30 and 2024-06-10.
- **Depth:** ["Graceful shutdown in Kubernetes"](https://learnkube.com/graceful-shutdown) follows a Pod's removal through to the iptables rules.
  ["Validating Kubernetes YAML for best practice and policies"](https://learnkube.com/validating-kubernetes-yaml) compares six tools, as they stood in 2020.
- **Accuracy:** An article can be rewritten without a new date.
  The [policy article](https://learnkube.com/kubernetes-policies) is dated 2020-07, and covers an API that came years later.
- **Independence:** Sells training, and [sponsored content](https://learnkube.com/sponsorships) whose topics the sponsor picks.
- **Cite:** For how something works, after checking it against `kubernetes-docs`, because the dates don't show an article's age.
  The [production readiness checklist](https://learnkube.com/production-best-practices) can also support a recommendation that another unmarked citable source makes, but never alone.
  Never cite a sponsored article or series, or cite LearnKube on training.
  The [Kubernetes rightsizing](https://learnkube.com/kubernetes-rightsizing) guide is sponsored, and ["Setting the right requests and limits in Kubernetes"](https://learnkube.com/setting-cpu-memory-limits-requests) is now its first chapter, so don't cite either one.

### `linux-notes`: Citable

Citable on recovering clusters and volumes, from an engineer who writes up failures on real clusters.

- **Longevity:** Kubernetes posts since [2022-09-09](https://thelinuxnotes.com/how-to-install-graphhopper-with-nginx-ingress-controller-and-tls-custom-certificate-in-kubernetes/), with the latest from 2026-11-27, the only one in 2026.
- **Depth:** ["Longhorn fsync Data Loss After a Full Crash"](https://thelinuxnotes.com/longhorn-zero-filled-files-after-full-cluster-crash/) traces empty files to a storage protocol with no flush.
- **Accuracy:** The [etcd recovery post](https://thelinuxnotes.com/recovering-a-kubernetes-cluster-after-losing-control-plane-nodes/) was revised in 2026-10, and says what the original got wrong.
- **Authorship:** The writer gives only a first name, Evgheni.
- **Cite:** The recovery and storage posts.
  The installation guides and the general best practices list are thin, so don't cite them.
- **Re-evaluate:** If no Kubernetes post follows by 2027-11-27.

### `matt-farina`: Watch list

Blocked on dormancy: the latest Kubernetes post is from 2025-11-19, and the 2026 posts are on other subjects.

- **Depth:** ["Helm vs Kustomize: Managing Complexity"](https://codeengineered.com/blog/2018/helm-kustomize-complexity/) argues for Helm, but it's from 2018, before Helm 3.
- **Conflict of interest:** A Helm maintainer, as that post says.
- **Use:** For the case in favour of Helm, to follow to a citable source.
- **Re-evaluate:** On a new post about Helm.

### `robert-melcher`: Watch list

Dormant on Kubernetes: the latest post is from 2025-10-27.

- **Dormancy:** The blog is active, with a post from 2026-12-26, and still covers backups, but not of a cluster.
- **Depth:** ["Restoring from Longhorn Backups"](https://merox.dev/blog/longhorn-backup-restore/) restores six applications, and says which controllers undo a manual scale-down.
- **Conflict of interest:** Sells [server and backup work](https://merox.dev/work-with-me/) to small companies.
- **Use:** For the steps a restore needs.
  Cite `linux-notes` or `kubernetes-docs`.
- **Re-evaluate:** On a new Kubernetes post.

### `robert-wimmer`: Citable, **Corroborate.**

Citable on upgrades, beside another source: much of each post restates the release notes, with first-hand advice between.

- **Scope:** Self-managed clusters built with the writer's own Ansible roles, not kubeadm or a managed service.
- **Longevity:** Posts since [2018-09-01](https://www.tauceti.blog/posts/kubernetes-the-not-so-hard-way-with-ansible-the-basics/), with the latest from 2026-11-09.
- **Depth:** The [1.34 to 1.35 notes](https://www.tauceti.blog/posts/kubernetes-upgrade-notes-1.34-1.35/) warn which etcd version to pass through first.
- **Accuracy:** The [1.32 to 1.33 notes](https://www.tauceti.blog/posts/kubernetes-upgrade-notes-1.32-1.33/) allow `kubectl` to be one "major" version ahead, where the version skew policy says minor.

### `rory-mccune`: Citable

Citable on security, from a contributor to the CIS benchmark and the [OWASP Kubernetes Top 10](https://www.mccune.org.uk/projects/).

- **Longevity:** Kubernetes posts since [2016-10-08](https://raesene.github.io/blog/2016/10/08/Kubernetes-From-Container-To-Cluster/), with the latest from 2026-11-27.
- **Depth:** ["When is read-only not read-only?"](https://raesene.github.io/blog/2024/11/11/When-Is-Read-Only-Not-Read-Only/) shows how a read permission allowed commands to run in a Pod.
  It was right for its version, but since 1.35 the API server also requires `create`.
  ["Using the API server proxy to bypass network policies"](https://raesene.github.io/blog/2026/08/21/api-server-proxy-netpol-bypass/) demonstrates a gap between tenants.
- **Accuracy:** ["Fun with CRDs"](https://raesene.github.io/blog/2021/11/01/fun-with-CRDs/) was corrected two days after it was published.
- **Conflict of interest:** Works at Datadog, which sells security monitoring.
  Never cite Rory McCune alone on adopting a Datadog product.
- **Cite:** For how an attack or a control works.
  Tools in the posts are often proofs of concept, and say so, so don't recommend one from here.

### `yurii-rochniak`: Watch list

Blocked on longevity: about one Kubernetes post a year since 2019, with three gaps of over a year.

- **Depth:** ["Testing Helm Charts"](https://grem1.in/post/helm-testing-pt2/) runs Kubeconform and policy checks on rendered charts, and weighs the false positives.
- **Use:** For what to check in CI.
  Cite `kostis-kapelonis`, `learnkube`, or `brian-grant`.
- **Re-evaluate:** After a year of steadier writing.
  The two posts from 2026 are on Medium, and couldn't be read when this was vetted.

## Decision log

<!-- prettier-ignore -->
| Date | Decision | Detail |
| --- | --- | --- |
| 2026-12-30 | Changed what `learnkube` can be cited for | Its production readiness checklist can support a recommendation that another unmarked citable source makes. Its requests and limits article is no longer citable, because it's now the first chapter of a sponsored guide |
| 2026-12-29 | Watch-listed `christophe-tafani-dereeper` | The latest post about Kubernetes is from 2025-03-25, over a year ago. The writer still publishes, but on other subjects |
| 2026-12-29 | Widened `john-howard` to cover choosing workload identity over a cloud or AI provider's stored, long-lived API key or access key | A post from 2026-12-02 makes that choice, and gives the Kubernetes setup. A second citable source must support the reason, that a short-lived credential is safer than a long-lived one. The limits on service meshes, Istio, Agentgateway, and NetworkPolicy stay |
| 2026-12-27 | Admitted the first 10 sources | All 10 have at least two years of writing, with posts in 2026. `robert-wimmer` is marked `**Corroborate.**`, because its depth is thin |
| 2026-12-27 | Watch-listed `colin-breck`, `matt-farina`, `robert-melcher`, and `yurii-rochniak` | The first three have written nothing on Kubernetes for over a year. The fourth has three gaps of over a year |
| 2026-12-27 | Named two repositories as references (no roster change) | `kubernetes/enhancements` and `kubernetes/kubernetes` can support a reference fact, or corroborate a roster-sourced claim. `kubernetes/website` stays part of `kubernetes-docs` and `kubernetes-blog` |
