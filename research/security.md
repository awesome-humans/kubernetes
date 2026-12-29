---
targets: [kubernetes-1.38]
last-reviewed: 2026-12-28
sources: [john-howard, kubernetes-blog, kubernetes-docs, learnkube, rory-mccune]
---

# Security: the parts still held

**Question:** Which parts of the Security research can't be an opinion yet, and what is each one waiting for?

[opinions/security.md](../opinions/security.md) has everything else from this topic. Two parts stay here:

- **[Workload identity](#workload-identity)** waits for a source that the roster lets an opinion cite for it.
- **[External secret stores](#external-secret-stores)** waits for the External secret stores topic in phase 8 of [PLAN.md](../PLAN.md).

## Workload identity

**Recommendation, held:** where another system accepts workload identity, use it, and store no Secret for that system. The app proves who it is with a short-lived token for its ServiceAccount, and the other system decides what that account can do.

The opinion already states the sourced facts. A service account can identify a Pod to an external service, and a projected token with that service's `audience` expires and rotates. What's missing is a citable source for choosing it over a stored key.

**Sources that recommend it,** read again on 2026-12-29:

- **`john-howard`** is the most direct one on the roster. The post says that API keys "are hard to manage, easy to leak", calls a gateway's long-lived provider key "arguably the more important key to remove", and replaces it with workload identity. Its Kubernetes example mounts projected tokens, one for each provider's audience ([John Howard: Keyless LLM access with Agentgateway](https://blog.howardjohn.info/posts/keyless-llm-gateway/), 2026-12-02). Two things limit it:
  - The roster cites `john-howard` "For how networking and charts work", which doesn't cover this.
  - The post is about one kind of app, a gateway to language models, and that gateway is the employer's product.
- **`learnkube`** says "do not give it a fixed access key", and "Workload identity is the right method", for any cloud resource ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices#your-security), 2026-05-06). The roster cites it only for how something works.

**Sources that support the reasoning, and don't make the recommendation:**

- **`kubernetes-docs`** says to "use short lifetimes where possible" for infrastructure credentials ([Kubernetes: Securing a Cluster](https://kubernetes.io/docs/tasks/administer-cluster/securing-a-cluster/#rotate-infrastructure-credentials-frequently)). It names a cloud API as a use for a service account, and doesn't compare that with a stored key ([Kubernetes: Service Accounts](https://kubernetes.io/docs/concepts/security/service-accounts/#use-cases)). "Use short-lived Secrets" is advice to cluster administrators ([Kubernetes: Good practices for Kubernetes Secrets](https://kubernetes.io/docs/concepts/security/secrets-good-practices/#least-privilege-secrets)).
- **`kubernetes-blog`** says that rotated service account tokens let workloads authenticate to external services "without needing persistent secrets". The post recommends the kubelet's use of them for image pulls, not an app's ([Kubernetes Blog: From Secrets to Service Accounts](https://kubernetes.io/blog/2025/05/07/kubernetes-v1-33-wi-for-image-pulls/), 2025-05-07).
- **`rory-mccune`** has nothing on it, on either site.

**The strongest source outside the roster is Christophe Tafani-Dereeper,** who isn't vetted, so no opinion can cite this. On giving a Pod long-lived AWS keys, the post says "we want to avoid this option as much as possible", because they're "one of the most common causes for data breaches". It then recommends workload identity instead ([Christophe Tafani-Dereeper: Attacking and securing cloud identities in managed Kubernetes, part 1](https://securitylabs.datadoghq.com/articles/amazon-eks-attacking-securing-cloud-identities/), 2023-05-16). `vet-source` would have to weigh dormancy: the writer still publishes, but the latest post found on Kubernetes is from 2025-03-25.

**What promotes it:** the maintainer widens the `john-howard` note to cover workload identity, or `vet-source` admits a source that recommends it. If neither happens, discard this part.

**If it's promoted,** keep these conditions:

- Grant the identity only what the app needs, because an attacker in the Pod can use it too.
- Allow egress to the endpoints it uses.
- Follow the provider's own documentation for the setup, and ask the cluster's operator whether the trust is in place.
- Some credentials still need a Secret, such as a password for a database that can't use identity.

## External secret stores

**Question, held:** which tool should connect an external secret store to a cluster? It's the cluster operator's choice, so it moves to the External secret stores topic in phase 8 of [PLAN.md](../PLAN.md).

No citable source chooses a tool. `learnkube` compares the same two on where the value ends up, and recommends neither over the other ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices#your-security), 2026-05-06). The sources also differ on whether to add a store at all:

- `kubernetes-docs` says to consider "using external Secret store providers" ([Kubernetes: Secrets](https://kubernetes.io/docs/concepts/configuration/secret/)).
- `rory-mccune` says that in many cases, "the built-in Kubernetes secret support is perfectly adequate" ([Rory McCune: Kubernetes security fundamentals: Secrets](https://securitylabs.datadoghq.com/articles/kubernetes-security-fundamentals-part-8/), 2026-05-08).
- `learnkube` says that for production credentials, "the usual approach is to keep the source of truth in a dedicated secret manager", in its checklist.

These are the two projects' own descriptions, read on 2026-12-28:

| Point                        | [Secrets Store CSI Driver](https://secrets-store-csi-driver.sigs.k8s.io/) 1.6.2                                                                                                                   | [External Secrets Operator](https://external-secrets.io/latest/) 3.0.0                                                                                         |
| ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Where the value goes         | [A volume in the Pod](https://secrets-store-csi-driver.sigs.k8s.io/)                                                                                                                              | [A Kubernetes Secret](https://external-secrets.io/latest/introduction/overview/)                                                                               |
| Kubernetes Secret needed     | No. [Copying into one](https://secrets-store-csi-driver.sigs.k8s.io/topics/sync-as-kubernetes-secret) is optional, and [alpha](https://secrets-store-csi-driver.sigs.k8s.io/#alpha-functionality) | Yes, because [the operator writes to one](https://external-secrets.io/latest/api/externalsecret/)                                                              |
| Updates a changed value      | Off by default, and [alpha](https://secrets-store-csi-driver.sigs.k8s.io/topics/secret-auto-rotation)                                                                                             | [On by default, at an interval](https://external-secrets.io/latest/api/externalsecret/#periodic)                                                               |
| Access to Kubernetes Secrets | None, [unless you turn copying on](https://secrets-store-csi-driver.sigs.k8s.io/topics/best-practices)                                                                                            | [All Secrets in all namespaces](https://external-secrets.io/latest/guides/security-best-practices/#role-based-access-control-rbac), unless you scope it to one |

**Advisories, checked 2026-12-28** in the GitHub Advisory Database and each project's repository: neither version has an open one. The driver's latest is from 2023, fixed in 1.3.3. The operator has had 12 since 2024-09, one of them critical, and 2.15.0 fixed the latest on 2026-11-10.
