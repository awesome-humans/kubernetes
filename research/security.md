---
targets: [kubernetes-1.38]
last-reviewed: 2026-12-28
sources:
  [
    denis-germain,
    john-howard,
    kubernetes-blog,
    kubernetes-docs,
    learnkube,
    rory-mccune,
  ]
---

# Security for people deploying apps

**Question:** What should somebody deploying an app to a Kubernetes cluster do to run it securely, on the current stable minor version and every supported one? The reader writes the app's manifests, and doesn't run the cluster.

**Recommendation:** Run every container at the `restricted` Pod Security level with a read-only root filesystem, and mount no API token unless the app calls the API. Then grant exact permissions, and use workload identity instead of a stored Secret where you can. Mount other Secrets as files, deny traffic by default, and pin images by digest. Everything in this paragraph is stable on 1.35 to 1.38, the versions that [Kubernetes: Releases](https://kubernetes.io/releases/) supports on 2026-12-28. The last item in the list below, user namespaces, is stable from 1.36, and beta in 1.35.

In order of importance:

1. [Set the security context](#security-context) to `restricted`, plus `readOnlyRootFilesystem: true`.
2. [Turn off the API token](#service-accounts-and-api-tokens), and give each app its own service account.
3. [Name each resource and verb](#rbac-for-an-app-that-calls-the-api) when an app does call the API.
4. [Use workload identity](#secrets) where the other system accepts it. Mount other Secrets as files, and keep their values out of Git.
5. [Deny traffic by default](#networkpolicy-for-one-app) in both directions, and allow DNS.
6. [Pin the image by digest](#images), and prefer one without a shell.
7. [Use a user namespace](#user-namespaces) for a container that has to run as root.

No source ranks all seven, so the order is a judgement that rests on this topic's own reading. `denis-germain` supports only the first and last places. The post puts a non-root image with a read-only filesystem and no capabilities first, then Pod Security levels, which are both in item 1. It puts user namespaces, item 7, last, and doesn't rank items 2 to 6 ([Denis Germain: Kubernetes UserNamespaces: the overhyped GA feature](https://blog.zwindler.fr/en/2026/04/28/kubernetes-usernamespaces-the-overhyped-ga-feature/), 2026-04-28).

These settings limit what a compromised app can do, and don't make a container a safe place for hostile code. `rory-mccune` built a working breakout from a public kernel exploit with a language model. The post concludes that when an attacker can run code in a container, "you can't rely on that container for isolation at all" ([Rory McCune: Do containers still contain?](https://raesene.github.io/blog/2026/06/03/do-containers-still-contain/), 2026-06-03).

**What was tested:** each result marked "tested" comes from real API servers for 1.35.0, 1.36.2, 1.37.0, and 1.38.0, on 2026-12-28. An API server runs no Pods, so anything a kubelet, a container runtime, or a network plugin does is marked "untested". [Dry-run results](#dry-run-results) has the details.

## Security context

**Set every field that `restricted` requires, in the manifest, even when the namespace doesn't enforce the level.** The level requires these fields for a Linux container ([Kubernetes: Pod Security Standards](https://kubernetes.io/docs/concepts/security/pod-security-standards/#restricted), `kubernetes-docs`):

| Field                      | Allowed value                     | Set it on        |
| -------------------------- | --------------------------------- | ---------------- |
| `runAsNonRoot`             | `true`                            | Pod or container |
| `runAsUser`                | Unset, or any number except `0`   | Pod or container |
| `seccompProfile.type`      | `RuntimeDefault` or `Localhost`   | Pod or container |
| `allowPrivilegeEscalation` | `false`                           | Each container   |
| `capabilities.drop`        | A list that includes `ALL`        | Each container   |
| `capabilities.add`         | Unset, or only `NET_BIND_SERVICE` | Each container   |

It allows eight volume types: `configMap`, `csi`, `downwardAPI`, `emptyDir`, `ephemeral`, `persistentVolumeClaim`, `projected`, and `secret`. Any other type is refused, including `hostPath`.

It also includes everything in `baseline`, such as no host namespaces and no privileged containers. The fields are in the [Pod API reference](https://kubernetes.io/docs/reference/kubernetes-api/workload-resources/pod-v1/).

Three independent sources support the level or its fields:

- `learnkube` calls it "the profile most production application namespaces should aim for" ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices#your-security), 2026-05-06).
- `rory-mccune` recommends "at least the baseline policy and ideally using the restricted policy" ([Rory McCune: PCI Compliance for Kubernetes in detail, Part 3](https://raesene.github.io/blog/2022/10/15/PCI-Kubernetes-Section3-workload-security/), 2022-10-15).
- `denis-germain` ranks the levels second, after non-root images, in the post above.

### What `restricted` leaves out

**`restricted` doesn't check any of these, so set them yourself.** The first three were tested: a namespace that enforces the level admitted a Pod with each one.

- **A writable root filesystem:** set `readOnlyRootFilesystem: true`. `learnkube` says the level "does not cover every hardening setting", and names this field. `kubernetes-docs` recommends it too ([Kubernetes: Application Security Checklist](https://kubernetes.io/docs/concepts/security/application-security-checklist/#security-context-container)), and so does `denis-germain`.
- **An API token:** see [Service accounts and API tokens](#service-accounts-and-api-tokens).
- **An image tagged `latest`:** see [Images](#images).
- **A shell in the image:** see [Images without a shell](#images-without-a-shell).
- **Network access and RBAC:** neither is part of a Pod's specification, so the level can't check them.

### What breaks in practice

- **An image that runs as root doesn't start.** The kubelet checks a `runAsNonRoot` image "to ensure that it does not run as UID 0 (root) and fail to start the container if it does" ([Kubernetes: Pod](https://kubernetes.io/docs/reference/kubernetes-api/workload-resources/pod-v1/)). Untested.
- **An image with a user name instead of a number doesn't start either.** The kubelet's error says "cannot verify user is non-root" ([kubernetes/kubernetes: `security_context_others.go` at v1.38.0](https://github.com/kubernetes/kubernetes/blob/v1.38.0/pkg/kubelet/kuberuntime/security_context_others.go#L50)). Set `runAsUser` to the numeric user the image is built for. `learnkube` says to "define an explicit runAsUser" ([LearnKube: From Linux Primitives to Kubernetes Security Contexts](https://learnkube.com/security-contexts#summary-and-best-practices), 2025-08). Untested.
- **An app that writes outside a volume fails.** Mount an `emptyDir` at each path it writes to, such as `/tmp`, and set a `sizeLimit`. `learnkube` recommends both, in its checklist. Untested, because only a running container shows which paths an image writes to.
- **A port below 1024 might need the one capability that `restricted` allows.** Whether a non-root process can bind one depends on the runtime ([Rory McCune: Containers and Low Ports](https://raesene.github.io/blog/2021/07/03/containers-and-low-ports/), 2021-07-03). Listen on 8080 instead, and let the Service map port 80 to it.
- **An invalid capability name can have no effect and raise no error.** `rory-mccune` found that containerd ignored `CAP_SYS_ADMIN` and applied `SYS_ADMIN`, while CRI-O applied both ([Rory McCune: Cap or no cap](https://raesene.github.io/blog/2025/04/23/cap-or-no-cap/), 2025-04-23). Write capabilities without the `CAP_` prefix.
- **A Deployment that breaks the level is still accepted.** The `enforce` mode is "not applied to workload resources, only to the resulting pod objects" ([Kubernetes: Pod Security Admission](https://kubernetes.io/docs/concepts/security/pod-security-admission/#workload-resources-and-pod-templates)). In the test, the API server returned a warning and created the Deployment, and refused the same Pod created directly. Read the warnings from `kubectl apply`, and check that the new Pods start.

### Fields to set only when the app needs them

- **`fsGroup`:** for a persistent volume that the app's user can't write to. `kubernetes-docs` calls it optional, in the checklist.
- **`supplementalGroupsPolicy: Strict`:** stops the image's `/etc/group` from adding groups that no manifest shows ([Kubernetes Blog: Fine-grained Supplemental Groups Control Graduates to GA](https://kubernetes.io/blog/2025/12/23/kubernetes-v1-35-fine-grained-supplementalgroups-control-ga/), 2025-12-23). A node whose runtime lacks support rejects the Pod, and support starts at containerd 2.0 and CRI-O 1.31 ([Kubernetes: Configure a Security Context](https://kubernetes.io/docs/tasks/configure-pod-container/security-context/#supplementalgroupspolicy)). Only `kubernetes-blog` argues for it, through the feature's author.
- **A custom seccomp, AppArmor, or SELinux profile:** `kubernetes-docs` recommends the runtime's default seccomp profile, and lists the upkeep a custom one adds ([Kubernetes: Linux kernel security constraints](https://kubernetes.io/docs/concepts/security/linux-kernel-security-constraints/#seccomp-considerations)).

## User namespaces

**Set `hostUsers: false` when a container has to run as root, and make other containers non-root first.** The field maps the container's users to unprivileged users on the node. It's stable since 1.36, and beta and on by default in 1.35.

`restricted` stops checking `runAsNonRoot` and `runAsUser` for a Pod that sets it ([Kubernetes: User Namespaces](https://kubernetes.io/docs/concepts/workloads/pods/user-namespaces/#integration-with-pod-security-admission-checks)). In the test, the level admitted a Pod with `hostUsers: false` and `runAsUser: 0` on all four versions. Keep `runAsNonRoot: true` beside `hostUsers: false` unless the app needs root, because admission no longer catches a missing one.

The sources agree that it isn't a substitute for a non-root image, and disagree on what it adds to one:

- **Worth having:** `kubernetes-docs` says it can "reduce the damage a compromised container can do to the host or other pods in the same node". `learnkube` calls it "a useful extra isolation layer", but "not a reason to run normal applications as root by default", in its checklist.
- **Rarely worth it:** `denis-germain` says that once you're non-root, "the marginal gain of UserNS is negligible compared to the complexity it introduces". The post keeps it for image builds, hostile tenants, and old daemons that need root.

They also disagree on facts, and the documentation is the better record for each:

- **Storage:** `denis-germain` says that it "breaks existing storage in most cases". `kubernetes-docs` says files keep the same owners as without it, provided that the filesystem supports ID-mapped mounts. ext4 and XFS do, and NFS doesn't. Untested.
- **Requirements:** `denis-germain` gives Linux 5.19 and containerd 1.7. `kubernetes-docs` gives Linux 6.3 in practice, and containerd 2.0 or CRI-O 1.25.

An app's author often can't tell whether the nodes meet the requirements, so the template leaves the field out.

## Features that changed stage

Each stage was checked on 2026-12-28 against the KEP or the feature gates in the 1.38.0 source, not only the documentation.

| Feature                                         | 1.35                | 1.38                | Source                                                                                            |
| ----------------------------------------------- | ------------------- | ------------------- | ------------------------------------------------------------------------------------------------- |
| User namespaces, `hostUsers`                    | Beta, on by default | Stable since 1.36   | [KEP-127](https://www.kubernetes.dev/resources/keps/127/)                                         |
| `supplementalGroupsPolicy`                      | Stable              | Stable              | [KEP-3619](https://www.kubernetes.dev/resources/keps/3619/)                                       |
| `create` needed to exec over a WebSocket        | Beta, on by default | Stable              | [kubernetes#134577](https://github.com/kubernetes/kubernetes/pull/134577)                         |
| Credential check for an image already on a node | Beta, on by default | Beta, on by default | [KEP-2535](https://www.kubernetes.dev/resources/keps/2535/)                                       |
| Owner of Secret files, `defaultUser`            | Not available       | Beta, on by default | [Feature gates](https://kubernetes.io/docs/reference/command-line-tools-reference/feature-gates/) |
| Seccomp profiles from a registry, `type: OCI`   | Not available       | Alpha, off          | [Feature gates](https://kubernetes.io/docs/reference/command-line-tools-reference/feature-gates/) |

Two documentation pages are out of date. The security context page still calls `supplementalGroupsPolicy` beta, although its KEP and the 1.35 source say stable. The Linux kernel constraints page says user namespaces are "still in early stages of development".

### Coming next

**`defaultUser` on a Secret volume is beta in 1.38 as of 2026-12-28, not yet an opinion.** It sets the owner of the mounted files, for software that refuses a key file it doesn't own. `restricted` rules out the usual fix, an init container that runs `chown` as root ([Kubernetes Blog: A Better Way to Configure File Owner of Volume Files](https://kubernetes.io/blog/2026/12/18/kubernetes-v1-38-atomic-write-volume-user-fields-beta/), 2026-12-18).

Don't use it while you support older versions. In the test, 1.35 and 1.36 refused the field as unknown, and 1.37 accepted the Pod and dropped the field without an error.

## Service accounts and API tokens

**Give each app its own ServiceAccount, and set `automountServiceAccountToken: false` on both the account and the Pod.** By default, Kubernetes mounts a token for the API server into every Pod. It does so even when the app never calls the API.

- `kubernetes-docs` says to set it to `false` "unless the pod specifically requires access to the Kubernetes API to operate" ([Kubernetes: Application Security Checklist](https://kubernetes.io/docs/concepts/security/application-security-checklist/#service-account)).
- `learnkube` says that for an app that doesn't call the API, "this token just adds extra risk", and gives each workload an account with no RoleBindings, in its checklist.
- `denis-germain` names the token as a path to other workloads that user namespaces don't close.

The Pod's setting takes precedence over the account's ([Kubernetes: Configure Service Accounts for Pods](https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/#opt-out-of-api-credential-automounting)). In the test, an account set to `false` left the token out, and a Pod set to `true` brought it back. Setting both is this topic's own suggestion: the account covers a Pod that forgets, and the Pod shows its reader the decision.

**An app needs a token in two cases:**

- **It calls the Kubernetes API,** as an operator or a controller does. Set `automountServiceAccountToken: true` on that Pod only, and [allow its egress to the API server](#networkpolicy-for-one-app).
- **It proves its identity to another system,** such as a cloud provider or a secret store. Mount a [projected token](https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/#serviceaccount-token-volume-projection) with that system's `audience`, and leave `automountServiceAccountToken` as `false`. In the test, that Pod kept its projected token and got no API token. For when to use one, see [Workload identity](#workload-identity).

Never create a Secret of type `kubernetes.io/service-account-token`. Those tokens "don't expire and don't rotate" ([Kubernetes: Service Accounts](https://kubernetes.io/docs/concepts/security/service-accounts/#get-a-token)).

## RBAC for an app that calls the API

**Write a Role in the app's own namespace that names each resource and verb, and add `resourceNames` where the app knows the name.** Avoid wildcards, because they also cover every resource type added later ([Kubernetes: RBAC Good Practices](https://kubernetes.io/docs/concepts/security/rbac-good-practices/#least-privilege)). `learnkube` starts from no permissions and adds them "one by one until the workload works", in its checklist.

This lets an app read one ConfigMap:

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: config-reader
automountServiceAccountToken: false
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: config-reader
rules:
  - apiGroups: [""]
    resources: [configmaps]
    resourceNames: [web-settings]
    verbs: [get]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: config-reader
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: config-reader
subjects:
  - kind: ServiceAccount
    name: config-reader
```

Checked with a strict server-side dry run on 1.35.0, 1.36.2, 1.37.0, and 1.38.0, on 2026-12-28. The same rule, bound to a test user, allowed `get` on `web-settings`, and refused another ConfigMap and a list.

### Permissions that grant more than they appear to

| Permission                             | What it also grants                               | Checked                                   |
| -------------------------------------- | ------------------------------------------------- | ----------------------------------------- |
| `list` or `watch` on `secrets`         | The value of every Secret in scope                | `list` tested, with `get` refused         |
| `create` on `pods`, or on a Deployment | Every Secret and service account in the namespace | Untested, because no Pod ran              |
| `create` on `serviceaccounts/token`    | A token for any account in scope                  | Tested                                    |
| `get` on `nodes/proxy`                 | Commands in any container on the node             | Untested, because it needs a kubelet      |
| `patch` on the app's own `namespaces`  | A weaker Pod Security level, set by label         | Tested, from `restricted` to `privileged` |
| `escalate`, `bind`, or `impersonate`   | Rights that the app doesn't hold                  | Untested                                  |

[Kubernetes: RBAC Good Practices](https://kubernetes.io/docs/concepts/security/rbac-good-practices/#privilege-escalation-risks) (`kubernetes-docs`) lists all six. Two have independent support:

- **Secrets:** `rory-mccune` describes both the `list` case and the Pod case ([Rory McCune: Kubernetes security fundamentals: Secrets management](https://securitylabs.datadoghq.com/articles/kubernetes-security-fundamentals-part-8/), 2026-05-08).
- **`nodes/proxy`:** `denis-germain` found it in the charts of common tools, and replaced it with `nodes/pods` ([Denis Germain: nodes/proxy GET: One Kubernetes permission too many](https://blog.zwindler.fr/en/2026/05/19/nodes/proxy-get-one-kubernetes-permission-too-many/), 2026-05-19).

**Don't repeat the older advice that `get` on `pods/exec` runs commands.** `rory-mccune` showed that it did in 1.31 ([Rory McCune: When is read-only not read-only?](https://raesene.github.io/blog/2024/11/11/When-Is-Read-Only-Not-Read-Only/), 2024-11-11). Since 1.35, the API server also requires `create` ([kubernetes#134577](https://github.com/kubernetes/kubernetes/pull/134577)). In the test, a WebSocket request with only `get` was refused on all four versions. A cluster can still turn the check off before 1.38, so don't grant `get` on it either. The `nodes/proxy` case remains, because the kubelet [still authorises that request with `get`](https://kubernetes.io/docs/reference/access-authn-authz/kubelet-authn-authz/#kubelet-authorization).

## Secrets

### Workload identity

**Where the other system accepts workload identity, use it, and store no Secret.** The app proves who it is with a short-lived token for its ServiceAccount, and the other system decides what that account can do.

- `learnkube` recommends it for any cloud resource: "do not give it a fixed access key", and "Workload identity is the right method". Fixed credentials leak easily and are hard to change ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices#your-security), 2026-05-06).
- `kubernetes-docs` lists a ServiceAccount's tokens as an [alternative to a Secret](https://kubernetes.io/docs/concepts/configuration/secret/#alternatives-to-secrets) between apps in one cluster. It also names cloud APIs as a [use for service accounts](https://kubernetes.io/docs/concepts/security/service-accounts/#use-cases).

Give each app its own ServiceAccount, and a [projected token](#service-accounts-and-api-tokens) with the other system's `audience`. Grant that identity only what the app needs, because an attacker in the Pod can use it too. Allow egress to the endpoints it uses. The setup differs for each provider, so follow the provider's own documentation, and ask the cluster's operator whether the trust is in place.

The test showed that the token volume is added to the Pod. Whether a provider accepts the token is untested.

**Some credentials still need a Secret or an external store,** such as a third party's API key, or a password for a database that can't use identity. The template's database is that case. An app can also use its identity to log in to an external store.

### Mounting a Secret

**Mount a Secret as a read-only file, in only the container that needs it.** Two independent sources prefer files to environment variables:

- `rory-mccune` says a mounted file is better because "an application's environment variables are often captured for debugging", in the Secrets management post above.
- `learnkube` says variables "might show up in debug output, process listings, or crash dumps". It adds that a mounted file updates in a running Pod, and a variable doesn't, in its checklist.

`kubernetes-docs` describes both ways and doesn't choose. A Secret mounted with `subPath` [doesn't receive updates](https://kubernetes.io/docs/concepts/configuration/secret/#using-secrets-as-files-from-a-pod), so mount the whole directory. The app has to read the file again to see a new value.

### What base64 and encryption at rest protect

- **base64 protects nothing.** It "is not an encryption method" ([Kubernetes: Good practices for Kubernetes Secrets](https://kubernetes.io/docs/concepts/security/secrets-good-practices/#avoid-sharing-secret-manifests)). `learnkube` and `rory-mccune` say the same.
- **By default, etcd holds the value unencrypted.** In the test, the password was readable in the bytes that etcd stored.
- **Encryption at rest covers a stolen etcd disk or backup.** A key that the API server holds locally doesn't protect against a compromised control plane host ([Kubernetes: Encrypting Confidential Data at Rest](https://kubernetes.io/docs/tasks/administer-cluster/encrypt-data/)). `rory-mccune` makes the same point about etcd and the API server on one node.
- **It never covers the API.** Anyone allowed to read the Secret, or to create a Pod in its namespace, still gets the value. Put apps that shouldn't share Secrets in separate namespaces.

Turning encryption on is the cluster operator's job. An app's author should ask whether it's on, and not depend on it.

### What belongs outside the cluster

**Keep the original value outside the cluster and outside Git, in plain or base64 form.** A Secret manifest in a repository is available "to everyone who can read the manifest", as `kubernetes-docs` puts it. The template therefore names a Secret and doesn't include one.

**Whether to add an external store depends on the threat, and the sources differ:**

- `kubernetes-docs` says to consider "using external Secret store providers" ([Kubernetes: Secrets](https://kubernetes.io/docs/concepts/configuration/secret/)).
- `rory-mccune` says that in many cases, "the built-in Kubernetes secret support is perfectly adequate". An external store adds finer access control and auditing, and is another system to run and patch.
- `learnkube` goes furthest. For production credentials, its checklist says that "the usual approach is to keep the source of truth in a dedicated secret manager", for auditing, versioning, and rotation.

No vetted source chooses a tool to connect a store. `learnkube` compares the same two on where the value ends up, in its checklist, and recommends neither over the other. These are the two projects' own descriptions:

| Point                        | [Secrets Store CSI Driver](https://secrets-store-csi-driver.sigs.k8s.io/) 1.6.2                                                                                                                   | [External Secrets Operator](https://external-secrets.io/latest/) 3.0.0                                                                                         |
| ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Where the value goes         | [A volume in the Pod](https://secrets-store-csi-driver.sigs.k8s.io/)                                                                                                                              | [A Kubernetes Secret](https://external-secrets.io/latest/introduction/overview/)                                                                               |
| Kubernetes Secret needed     | No. [Copying into one](https://secrets-store-csi-driver.sigs.k8s.io/topics/sync-as-kubernetes-secret) is optional, and [alpha](https://secrets-store-csi-driver.sigs.k8s.io/#alpha-functionality) | Yes, because [the operator writes to one](https://external-secrets.io/latest/api/externalsecret/)                                                              |
| Updates a changed value      | Off by default, and [alpha](https://secrets-store-csi-driver.sigs.k8s.io/topics/secret-auto-rotation)                                                                                             | [On by default, at an interval](https://external-secrets.io/latest/api/externalsecret/#periodic)                                                               |
| Access to Kubernetes Secrets | None, [unless you turn copying on](https://secrets-store-csi-driver.sigs.k8s.io/topics/best-practices)                                                                                            | [All Secrets in all namespaces](https://external-secrets.io/latest/guides/security-best-practices/#role-based-access-control-rbac), unless you scope it to one |

**Advisories, checked 2026-12-28** in the GitHub Advisory Database and each project's repository: neither version has an open one. The driver's latest is from 2023, fixed in 1.3.3. The operator has had 12 since 2024-09, one of them critical, and 2.15.0 fixed the latest on 2026-11-10.

## NetworkPolicy for one app

**Write one policy that selects the app's Pods and lists both `Ingress` and `Egress` in `policyTypes`.** If no other policy selects those Pods, that denies everything except what the rules allow. Then allow the callers, the app's own dependencies, and DNS.

- **Default deny:** `rory-mccune` says to start from a default deny position, to consider both directions, and to write the policy alongside the app's manifests ([Rory McCune: Kubernetes security fundamentals: Networking](https://securitylabs.datadoghq.com/articles/kubernetes-security-fundamentals-part-6/), 2025-01-28). `learnkube` and `kubernetes-docs` agree.
- **Other policies can allow more:** policies "do not conflict; they are additive", so a Pod gets what any policy that selects it allows ([Kubernetes: Network Policies](https://kubernetes.io/docs/concepts/services-networking/network-policies/#the-two-sorts-of-pod-isolation)). This policy can't narrow another one, such as an existing allow-all policy. Check every policy that selects the app's Pods, and ask the operator about cluster-wide ones, before you rely on the default deny.
- **Egress matters as much as ingress:** `rory-mccune` warns that open egress lets an attacker reach a cloud provider's instance metadata service.
- **DNS:** denying egress "also blocks DNS traffic" ([Kubernetes: Network Policies](https://kubernetes.io/docs/concepts/services-networking/network-policies/#default-deny-all-egress-traffic)). Allow port 53 on both UDP and TCP to the cluster's DNS Pods. The label `k8s-app: kube-dns` [matches CoreDNS too](https://kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/#check-if-the-dns-pod-is-running), but a distribution can use another label or namespace. Untested.
  - **With NodeLocal DNSCache:** Pods can send lookups to [an address on their own node](https://kubernetes.io/docs/tasks/administer-cluster/nodelocaldns/#configuration), which a rule for the DNS Pods might not match. Ask the operator whether the cluster uses it, and which address to allow with an `ipBlock`. If that rule fails, the plugin might not match nodes, as with the API server below. Untested.
- **The API server:** an app that calls the Kubernetes API also needs an egress rule for it, or an enforcing plugin can drop the connection however exact the Role is. The template has no such rule, because its app doesn't call the API.
  - **What to allow:** ask the cluster's operator for the API server's addresses and port, and allow them with an `ipBlock`. The app connects to the `kubernetes` Service in the `default` namespace ([Kubernetes: Accessing the Kubernetes API from a Pod](https://kubernetes.io/docs/tasks/run-application/access-api-from-pod/)).
  - **What to test:** either address can fail to match. A plugin might compare the Service's address or the API server's, because it's "not defined whether this happens before or after NetworkPolicy processing" ([Kubernetes: Network Policies](https://kubernetes.io/docs/concepts/services-networking/network-policies/#behavior-of-to-and-from-selectors)). Connect from the app's Pod. If that fails, also allow the Service's address and port, which the Pod has in `KUBERNETES_SERVICE_HOST` and `KUBERNETES_SERVICE_PORT_HTTPS`. Untested.
  - **If both rules fail:** ask the operator which plugin the cluster runs, and whether its `ipBlock` rules match nodes. In Cilium, they don't by default, so a rule for the API server's address doesn't match one that runs on a cluster node. Its documentation says to allow the `kube-apiserver` entity in a `CiliumNetworkPolicy` instead ([Cilium: Layer 3 Policies](https://docs.cilium.io/en/stable/security/policy/layer3/#selecting-pods-or-nodes-with-cidr-ipblock)). For another plugin, follow its own documentation. Untested.
- **Name the namespace:** a `podSelector` alone matches only the policy's own namespace. Combine it with `kubernetes.io/metadata.name`, which the control plane sets, in one list item. Two list items mean "either", not "both".

**It depends on the network plugin.** Without one that enforces it, a NetworkPolicy "will have no effect", and the API server accepts it anyway. Flannel's default setup is one example. `denis-germain` tested a deny-all policy there that blocked nothing, and later corrected the post to say that Flannel has an optional setting for it ([Denis Germain: Flannel and NetworkPolicies](https://blog.zwindler.fr/en/2026/03/15/flannel-and-networkpolicies-how-to-add-support-with-cilium-in-cni-chaining-mode/), 2026-03-15). Test from another Pod that a blocked connection fails. The API server test can't show this.

**It isn't strong identity, and the sources weigh that differently:**

- `john-howard` argues that a policy is only as good as Pod labels, which are rarely access-controlled, and prefers TLS identity from a service mesh ([John Howard: NetworkPolicy: the wrong solution to the right problem](https://blog.howardjohn.info/posts/netpol-api/), 2024-08-09). The author works for a company that sells service mesh products, so the roster doesn't allow citing the post alone against NetworkPolicy.
- `rory-mccune` shows a tenant who can edit a Pod's status reaching another tenant through the API server's proxy ([Rory McCune: Using the API server proxy to bypass network policies](https://raesene.github.io/blog/2026/08/21/api-server-proxy-netpol-bypass/), 2026-08-21). The 2025 post above still recommends default deny.

Both are reasons to authenticate callers in the app as well. Neither is a reason to leave the network open.

## Images

**Deploy by digest, and leave `imagePullPolicy` unset.** A registry can move a tag to another image, and a digest always names the same one ([Kubernetes: Images](https://kubernetes.io/docs/concepts/containers/images/#image-names)).

The sources agree on avoiding `latest`, and differ on how far to go:

- `kubernetes-docs` accepts "a meaningful tag such as v1.42.0 and/or a digest".
- `learnkube` says to use a clear version tag, and the digest "if you need a fixed reference", in its checklist.
- `rory-mccune` recommends signatures or digests, and calls a digest "quite a cumbersome thing to do" because it changes with every patch, in the workload security post above.

Kustomize keeps the change to one line. The digest goes in one [`images`](https://kubectl.docs.kubernetes.io/references/kustomize/kustomization/images/) entry that a pipeline updates, and the Deployment stays the same. That this makes a digest cheap enough to require is this topic's own judgement, and is unsupported.

**Pull policy:** in the test, an unset policy became `IfNotPresent` for a digest and for a version tag, and `Always` for `latest` or no tag. `IfNotPresent` is safe with a digest, because the content can't change.

**Private images:** `Always` used to be the way to stop a Pod from using a private image that another Pod had pulled. Since 1.35, the kubelet [checks the credentials](https://kubernetes.io/docs/concepts/containers/images/#ensureimagepullcredentialverification) for an image already on the node. That feature is beta, so don't rely on it alone in a shared cluster. Untested.

### Images without a shell

**Prefer an image with no shell or package manager, often called distroless.** An attacker who gets in has fewer tools, and the image has less to patch. It doesn't replace the security context, because an attacker can still run code inside the app's own process.

- `learnkube` says that in production, "perhaps distroless images are more appropriate". Without a shell, an attacker "won't be able to do as much damage" ([LearnKube: 3 simple tricks for smaller Docker images](https://learnkube.com/blog/smaller-docker-images), 2018-02-12, modified 2019-04-14). Its 2026 checklist rules out package managers in the runtime image, and doesn't mention shells.
- `denis-germain` says that non-root plus distroless "does better, or just as well" than user namespaces. The post makes two exceptions: the impact after a container escape, and user IDs shared between Pods.
- `kubernetes-docs` says that distroless images "reduce attack surface", and doesn't tell you to use them ([Kubernetes: Ephemeral Containers](https://kubernetes.io/docs/concepts/workloads/pods/ephemeral-containers/)).

The template needs no change for such an image, because nothing in it runs a shell.

**Debug it with `kubectl debug`, because `kubectl exec` has no shell to open.** The command adds a temporary container, with its own tools, to the running Pod. Pod Security admission checks that container too, so pass `--profile=restricted` where the namespace enforces the level ([Kubernetes: Debug Running Pods](https://kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/#ephemeral-container)). Untested.

The person debugging needs these permissions, as well as read access to Pods:

- **`patch` on `pods/ephemeralcontainers`:** adds the container, as the page above says.
- **`create` on `pods/attach`:** opens the interactive session. With `-i`, the command [attaches by default](https://kubernetes.io/docs/reference/kubectl/generated/kubectl_debug/), and attaching [needs `create`](https://kubernetes.io/docs/reference/command-line-tools-reference/feature-gates/#AuthorizePodWebsocketUpgradeCreatePermission).

Don't grant either to the app. The first alone lets the holder run any image inside a Pod that already exists, and the second lets them attach to a running container.

Scanning, signing, and building the image belong to CI.

## The template

**One Deployment with its ServiceAccount, Service, and NetworkPolicy, built with Kustomize.** It leaves out what belongs to somebody else or to another topic:

- **The Secret:** the app's author creates it outside Git.
- **The Namespace:** its labels set the Pod Security level, and an app that can change them can weaken it.
- **A policy that denies traffic for the whole namespace:** it also affects the namespace's other apps.
- **Probes, graceful shutdown, and replica placement:** Workloads.
- **CPU and memory values:** Resources. The template sets a memory limit equal to the request, because the documentation's checklist asks for one. The numbers are samples.
- **The gateway's own resources:** Networking.

Save this as `web.yaml`:

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: web
automountServiceAccountToken: false
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
spec:
  replicas: 2
  selector:
    matchLabels:
      app.kubernetes.io/name: web
  template:
    metadata:
      labels:
        app.kubernetes.io/name: web
    spec:
      serviceAccountName: web
      automountServiceAccountToken: false
      securityContext:
        runAsNonRoot: true
        runAsUser: 10001 # The numeric user that the image is built for
        runAsGroup: 10001
        seccompProfile:
          type: RuntimeDefault
      containers:
        - name: web
          image: registry.example.com/web # kustomization.yaml sets the digest
          ports:
            - name: http
              containerPort: 8080
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities:
              drop: [ALL]
          resources:
            requests:
              cpu: 100m
              memory: 128Mi
            limits:
              memory: 128Mi
          volumeMounts:
            - name: tmp
              mountPath: /tmp
            - name: database
              mountPath: /etc/web/database
              readOnly: true
      volumes:
        - name: tmp
          emptyDir:
            sizeLimit: 64Mi
        - name: database
          secret:
            secretName: web-database
---
apiVersion: v1
kind: Service
metadata:
  name: web
spec:
  selector:
    app.kubernetes.io/name: web
  ports:
    - name: http
      port: 80
      targetPort: http
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: web
spec:
  podSelector:
    matchLabels:
      app.kubernetes.io/name: web
  policyTypes: [Ingress, Egress]
  ingress:
    - from: # The namespace of the gateway that sends the app its traffic
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: gateway
      ports:
        - protocol: TCP
          port: http
  egress:
    - to: # Cluster DNS
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: kube-system
          podSelector:
            matchLabels:
              k8s-app: kube-dns
      ports:
        - protocol: UDP
          port: 53
        - protocol: TCP
          port: 53
    - to: # The app's own database
        - podSelector:
            matchLabels:
              app.kubernetes.io/name: web-database
      ports:
        - protocol: TCP
          port: 5432
```

Save this as `kustomization.yaml` beside it:

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
  - web.yaml
images:
  - name: registry.example.com/web
    digest: sha256:45b23dee08af5e43a7fea6c4cf9c25ccf269ee113168c19722f87876677c5cb2
```

**Checked** on 1.35.0, 1.36.2, 1.37.0, and 1.38.0, on 2026-12-28: `kubectl kustomize` built it, and the result passed a strict server-side dry run. The image and digest are samples, and no Pod ran.

**Kustomize:** each `kubectl` used its built-in version, 5.7.1, 5.8.1, 5.8.1, and 5.8.3 in that order. On 2026-12-28, the GitHub Advisory Database and the project's repository list no advisory for it.

## Dry-run results

The API servers came from envtest, through controller-runtime 0.25.3, with RBAC, Pod Security admission, and ServiceAccount admission on. They're the newest builds envtest has for each minor version. All of them ran on one machine, and were stopped afterwards.

| Check                                                             | 1.35.0  | 1.36.2  | 1.37.0            | 1.38.0  |
| ----------------------------------------------------------------- | ------- | ------- | ----------------- | ------- |
| Template, strict server-side dry run                              | Passed  | Passed  | Passed            | Passed  |
| RBAC manifest, strict server-side dry run                         | Passed  | Passed  | Passed            | Passed  |
| The template's Pod, created in a namespace enforcing `restricted` | Created | Created | Created           | Created |
| The Pod below, in the same namespace                              | Refused | Refused | Refused           | Refused |
| Seven Pods that each break the level in one or more ways          | Refused | Refused | Refused           | Refused |
| `hostUsers: false` with `runAsUser: 0`, in the same namespace     | Allowed | Allowed | Allowed           | Allowed |
| `defaultUser` on a Secret volume                                  | Refused | Refused | Dropped, no error | Allowed |
| Exec over a WebSocket with only `get` on `pods/exec`              | Refused | Refused | Refused           | Refused |

This Pod is valid, and `restricted` refuses it:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: refused
spec:
  containers:
    - name: web
      image: registry.example.com/web:1.2.3
```

The error names four missing settings: `allowPrivilegeEscalation`, `capabilities.drop`, `runAsNonRoot`, and `seccompProfile`. The Pod uses the namespace's `default` account, which the test created because envtest runs no controllers.

**What this can't show:**

- Whether an image starts as a non-root user, or with a read-only root filesystem.
- Whether a runtime applies seccomp, capabilities, or a user namespace.
- Whether a network plugin enforces the NetworkPolicy, or whether DNS works under it.
- Whether a mounted Secret updates.
- Whether an app that calls the Kubernetes API can reach it under a NetworkPolicy.

The weekly kind job in PLAN.md's template checks could cover the first four, except for user namespaces, which the template never turns on. The template can't cover the last one either, because its app never calls the API and its policy has no rule for the API server. Each needs a separate test: a Pod that sets `hostUsers: false`, and a Pod that calls the API under a policy that allows it.

## Kubernetes advisories

Read from the [official CVE feed](https://kubernetes.io/docs/reference/issues-security/official-cve-feed/) on 2026-12-28. The feed's repository has one open issue, [CVE-2020-8554](https://github.com/kubernetes/kubernetes/issues/97076), which lets a user who can create or edit a Service intercept other traffic.

Recent ones that turn a namespaced permission into a wider one are fixed in the latest patch of each supported version, including 1.38.0. Neither advisory mentions 1.38, so its status comes from the 1.38.0 source, which contains both fixes:

- **[CVE-2026-126533](https://github.com/kubernetes/kubernetes/issues/144790)** (high): a user who can create resources, and control Services, Pods, or Nodes, might get the garbage collector's token. Fixed in 1.35.12, 1.36.8, and 1.37.4, and present in the 1.38.0 source, through [kubernetes#144791](https://github.com/kubernetes/kubernetes/pull/144791).
- **[CVE-2026-2270](https://github.com/kubernetes/kubernetes/issues/142097)** (medium): write access to StatefulSets and ControllerRevisions allows a Pod in another namespace. Fixed in 1.35.9, 1.36.5, and 1.37.1, and present in the 1.38.0 source, where [`ApplyRevision`](https://github.com/kubernetes/kubernetes/blob/v1.38.0/pkg/controller/statefulset/stateful_set_utils.go#L602) restores only the `spec`.

They're the operator's to patch. For an app's author, they're a reason to leave write access out of a Role.

## Where the evidence is thin

- **The order of the seven recommendations** is unsupported as a whole. Don't promote it as sourced.
- **Setting `automountServiceAccountToken` in both places** is unsupported. Each place alone is sourced.
- **Restricting DNS egress to the DNS Pods** is only partly sourced. The documentation says to allow DNS, and doesn't give a manifest.
- **`supplementalGroupsPolicy: Strict`** has one source, the feature's author on `kubernetes-blog`.
- **Workload identity** has one source that recommends it outright, `learnkube`, and only for cloud resources. The roster cites `learnkube` only for how something works, so as a recommendation it's unsupported.
- **An image without a shell** has one direct recommendation, `learnkube`'s from 2018, and it's worded cautiously. The same roster limit applies, so it's unsupported too.
- **Withholding `get` on `pods/exec`** is unsupported. It follows from the check that a cluster can turn off before 1.38.
- **Not relying on the kubelet's image credential check alone** in a shared cluster is unsupported. It follows from the feature being beta.
- **Requiring a digest because Kustomize makes it cheap** is unsupported. The Kustomize reference shows how the field works, not what a digest costs to maintain.
- **An egress rule for the API server** follows from how NetworkPolicy works. No source read here gives a manifest, and it's untested.
- **Leaving `imagePullPolicy` unset with a digest** follows from documented behaviour. No source recommends it in those words.
- **User ID 10001** is a sample. `denis-germain` uses 65534, and `learnkube` uses 1000.

## Decisions for the maintainer

1. **User namespaces in the template:** leave `hostUsers` out, as here, or include it and require nodes that support it.
2. **Digest or tag:** require a digest, as here, or accept a version tag as `kubernetes-docs` and `learnkube` do. The argument that Kustomize makes a digest cheap has no source.
3. **The namespace:** leave the Namespace and a namespace-wide deny policy to the cluster topics, or ship them as a second template.
4. **External secret stores:** keep the comparison in this opinion, move it to a cluster topic, or drop it.
5. **Memory limit:** keep it in this template, or wait for the Resources topic.

## What this reveals about the repository

- **No opinion covers this topic.** Recommend `resolve-research`, to create `opinions/security.md` and one Deployment template with its `kustomization.yaml`.
- **No source from outside the roster supports a claim here,** so there's no `vet-source` candidate.
- **The roster's note on `rory-mccune` cites the 2024 `pods/exec` post for depth.** The post was right for its version, and its result no longer holds on a supported one. Add that to the note.
