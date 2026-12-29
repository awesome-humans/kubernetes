---
targets: [kubernetes-1.38]
last-reviewed: 2026-12-28
sources: [kubernetes-docs, learnkube, rory-mccune]
---

# External secret stores

**Question:** Which tool should connect an external secret store to a cluster?

This is what's left of the Security research. [opinions/security.md](../opinions/security.md) has the rest, including when an app needs a store at all. The choice of tool is the cluster operator's, so it waits for the External secret stores topic in phase 8 of [PLAN.md](../PLAN.md).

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
