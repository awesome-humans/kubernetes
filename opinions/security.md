---
targets: [kubernetes-1.38]
last-reviewed: 2026-12-28
sources:
  [denis-germain, john-howard, kubernetes-blog, kubernetes-docs, rory-mccune]
---

# Security

This opinion is for people deploying apps. Run every container at the `restricted` Pod Security level with a read-only root filesystem, and mount no API token unless the app calls the Kubernetes API. Grant exact permissions. Where a cloud or AI provider accepts workload identity, use it instead of a stored key. Mount other Secrets as files, deny traffic by default, and deploy an image without a shell by its digest.

Start from [templates/deployment/web.yaml](../templates/deployment/web.yaml) and its [kustomization.yaml](../templates/deployment/kustomization.yaml), which apply every setting here that fits any app. Everything here is stable in Kubernetes 1.35 to 1.38, except where the text says otherwise.

These settings limit what a compromised app can do. They don't make a container a safe place for hostile code: if an attacker can run code in a container, "you can't rely on that container for isolation at all" ([Rory McCune: Do containers still contain?](https://raesene.github.io/blog/2026/06/03/do-containers-still-contain/)).

## Opinions

### Security context

**Set every field that the `restricted` level requires, plus `runAsGroup` and `readOnlyRootFilesystem: true`, even when the namespace doesn't enforce the level.** The [Pod](https://kubernetes.io/docs/reference/kubernetes-api/core/pod-v1/) fields are:

| Field                      | Value                             | Set it on      | Required by `restricted` |
| -------------------------- | --------------------------------- | -------------- | ------------------------ |
| `runAsNonRoot`             | `true`                            | Pod            | Yes                      |
| `runAsUser`                | The image's numeric user, not `0` | Pod            | Only that it isn't `0`   |
| `runAsGroup`               | A numeric group, not `0`          | Pod            | No                       |
| `seccompProfile.type`      | `RuntimeDefault`                  | Pod            | Yes                      |
| `allowPrivilegeEscalation` | `false`                           | Each container | Yes                      |
| `capabilities.drop`        | `[ALL]`                           | Each container | Yes                      |
| `readOnlyRootFilesystem`   | `true`                            | Each container | No                       |

"Each container" includes init containers. Without `runAsGroup`, the primary group can be `0`, the root group, so the app can use files that group can access ([Kubernetes: Configure a Security Context for a Pod or Container](https://kubernetes.io/docs/tasks/configure-pod-container/security-context/)). `kubernetes-docs` recommends the fields to app developers, and defines the level ([Kubernetes: Application Security Checklist](https://kubernetes.io/docs/concepts/security/application-security-checklist/#base-security-hardening), [Kubernetes: Pod Security Standards](https://kubernetes.io/docs/concepts/security/pod-security-standards/#restricted)). `rory-mccune` recommends "ideally using the **restricted** policy for all general workloads" ([Rory McCune: PCI Compliance for Kubernetes in detail, Part 3](https://raesene.github.io/blog/2022/10/15/PCI-Kubernetes-Section3-workload-security/)). `denis-germain` puts a non-root image with a read-only filesystem and no capabilities first ([Denis Germain: Kubernetes UserNamespaces: the overhyped GA feature](https://blog.zwindler.fr/en/2026/04/28/kubernetes-usernamespaces-the-overhyped-ga-feature/)).

**Use only the volume types the level allows:** `configMap`, `csi`, `downwardAPI`, `emptyDir`, `ephemeral`, `persistentVolumeClaim`, `projected`, and `secret`. It refuses any other type, including `hostPath` ([Kubernetes: Pod Security Standards](https://kubernetes.io/docs/concepts/security/pod-security-standards/#restricted)).

Four things go wrong in practice:

- **The image runs as root, or names its user.** With `runAsNonRoot: true`, the kubelet refuses to start a container that would run as UID 0 ([Kubernetes: Pod](https://kubernetes.io/docs/reference/kubernetes-api/core/pod-v1/)). It also refuses an image whose user is a name, because it can't verify the number ([kubernetes/kubernetes: `security_context_others.go` at v1.38.0](https://github.com/kubernetes/kubernetes/blob/bc998a1c03da86cbfa27d4904077a94ac827033f/pkg/kubelet/kuberuntime/security_context_others.go#L50)). A numeric `runAsUser` fixes the second case. Untested.
- **The app writes outside a volume.** Mount an [`emptyDir`](https://kubernetes.io/docs/reference/storage/volume-types/#emptydir) volume at each path it writes to, such as `/tmp`. Its [`sizeLimit`](https://kubernetes.io/docs/reference/storage/volume-types/#emptydir) field limits the volume's capacity. Untested.
- **The app listens on a port below 1024.** Whether a non-root process can bind one depends on the container runtime ([Rory McCune: Containers and Low Ports](https://raesene.github.io/blog/2021/07/03/containers-and-low-ports/)). Listen on 8080, and map port 80 to it in the Service.
- **The API server accepts a Deployment that breaks the level.** Enforcement applies only to "the resulting pod objects" ([Kubernetes: Pod Security Admission](https://kubernetes.io/docs/concepts/security/pod-security-admission/#workload-resources-and-pod-templates)). Read the warnings from `kubectl apply`, and check that the new Pods start.

Set [`fsGroup`](https://kubernetes.io/docs/tasks/configure-pod-container/security-context/#set-the-security-context-for-a-pod) only when the app's user can't write to a persistent volume.

### User namespaces

**Set `hostUsers: false` when a container has to run as root, and make every other container non-root instead.** The field maps the container's root user to an unprivileged user on the node, which can "reduce the damage a compromised container can do to the host" ([Kubernetes: User Namespaces](https://kubernetes.io/docs/concepts/workloads/pods/user-namespaces/)). Once a container is non-root, the gain is "negligible compared to the complexity it introduces" ([Denis Germain: Kubernetes UserNamespaces: the overhyped GA feature](https://blog.zwindler.fr/en/2026/04/28/kubernetes-usernamespaces-the-overhyped-ga-feature/)).

The field is stable since 1.36, and beta and on by default in 1.35. Before you set it, check these with the cluster's operator ([Kubernetes: User Namespaces](https://kubernetes.io/docs/concepts/workloads/pods/user-namespaces/#before-you-begin)):

- **The nodes:** Linux 6.3 or later, with containerd 2.0 or CRI-O 1.25 or later.
- **The volumes:** every filesystem the Pod mounts supports ID-mapped mounts. NFS doesn't.

`restricted` doesn't check `runAsNonRoot` or `runAsUser` on a Pod that sets the field ([Kubernetes: User Namespaces](https://kubernetes.io/docs/concepts/workloads/pods/user-namespaces/#integration-with-pod-security-admission-checks)). Keep the other fields in the table above.

### Service accounts and API tokens

**Give each app its own [ServiceAccount](https://kubernetes.io/docs/reference/kubernetes-api/core/service-account-v1/), and set `automountServiceAccountToken: false` on the Pod unless the app calls the Kubernetes API.** Kubernetes otherwise mounts a token for the API server into every Pod. `kubernetes-docs` recommends both settings ([Kubernetes: Application Security Checklist](https://kubernetes.io/docs/concepts/security/application-security-checklist/#service-account)). An attacker who reads a token with broad permissions can use it to move to other workloads ([Denis Germain: Kubernetes UserNamespaces: the overhyped GA feature](https://blog.zwindler.fr/en/2026/04/28/kubernetes-usernamespaces-the-overhyped-ga-feature/)).

Set the field on the Pod, because the Pod's value takes precedence over the account's ([Kubernetes: Configure Service Accounts for Pods](https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/#opt-out-of-api-credential-automounting)).

**When the app calls the Kubernetes API,** set the field to `true` on that Pod only, grant it [a Role](#rbac-for-an-app-that-calls-the-api), and [allow its egress to the API server](#networkpolicy).

**When the app proves its identity to a system other than the API server,** leave the field `false`, and mount a projected token with that system's `audience`. A service account can identify a Pod to an external service, such as a cloud API whose provider lets you configure trust in the cluster. The projected token expires, and the kubelet rotates it ([Kubernetes: Service Accounts](https://kubernetes.io/docs/concepts/security/service-accounts/#get-a-token)). This is a fragment of a Pod's `spec`:

```yaml
automountServiceAccountToken: false
containers:
  - name: web
    volumeMounts:
      - name: payments-token
        mountPath: /var/run/secrets/payments
        readOnly: true
volumes:
  - name: payments-token
    projected:
      sources:
        - serviceAccountToken:
            audience: payments.example.com
            path: token
```

**Never create a Secret of type `kubernetes.io/service-account-token`.** Those tokens "don't expire and don't rotate" ([Kubernetes: Service Accounts](https://kubernetes.io/docs/concepts/security/service-accounts/#get-a-token)).

### RBAC for an app that calls the API

**Write a [Role](https://kubernetes.io/docs/reference/kubernetes-api/rbac/role-v1/) in the app's own namespace that names each resource and verb, and add `resourceNames` where the app knows the name.** Avoid wildcards, because a wildcard also covers every resource type added later ([Kubernetes: RBAC Good Practices](https://kubernetes.io/docs/concepts/security/rbac-good-practices/#least-privilege)). This lets an app read one ConfigMap:

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: config-reader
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

**Grant none of these unless the app's job needs it,** because each one gives more than its name says:

| Permission                             | What it also grants                               |
| -------------------------------------- | ------------------------------------------------- |
| `list` or `watch` on `secrets`         | The value of every Secret in scope                |
| `create` on `pods`, or on a Deployment | Every Secret and service account in the namespace |
| `create` on `serviceaccounts/token`    | A token for any account in scope                  |
| `get` on `nodes/proxy`                 | Commands in any container on the node             |
| `patch` on `namespaces`                | A weaker Pod Security level, set by label         |
| `escalate`, `bind`, or `impersonate`   | Rights that the app doesn't hold                  |

([Kubernetes: RBAC Good Practices](https://kubernetes.io/docs/concepts/security/rbac-good-practices/#privilege-escalation-risks))

A tool that asks for `nodes/proxy` might need only `nodes/pods`, which `denis-germain` replaced it with ([Denis Germain: nodes/proxy GET: One Kubernetes permission too many](https://blog.zwindler.fr/en/2026/05/19/nodes/proxy-get-one-kubernetes-permission-too-many/)).

`get` on `pods/exec` ran commands before 1.35 ([Rory McCune: When is read-only not read-only?](https://raesene.github.io/blog/2024/11/11/When-Is-Read-Only-Not-Read-Only/)). The API server now also requires `create`, and a cluster can turn that check off until 1.38 ([Kubernetes: Feature Gates](https://kubernetes.io/docs/reference/command-line-tools-reference/feature-gates/#AuthorizePodWebsocketUpgradeCreatePermission)).

### Secrets

**Where a cloud or AI provider accepts workload identity, use it instead of a stored, long-lived API key or access key.** The app gets access through a short-lived credential for its own service account, so there's no key to store. For a provider that takes a service account token, mount one as [Service accounts and API tokens](#service-accounts-and-api-tokens) shows. `john-howard` calls API keys "hard to manage, easy to leak", and replaces a gateway's long-lived provider keys this way ([John Howard: Keyless LLM access with Agentgateway](https://blog.howardjohn.info/posts/keyless-llm-gateway/)). `kubernetes-docs` gives the reason: "The shorter the lifetime of a secret or credential the harder it is for an attacker to make use of that credential" ([Kubernetes: Securing a Cluster](https://kubernetes.io/docs/tasks/administer-cluster/securing-a-cluster/#rotate-infrastructure-credentials-frequently)).

- **Set up the trust first.** The provider has to trust the cluster's service accounts, so follow its documentation, and ask the cluster's operator whether the trust is in place.
- **Grant the identity only what the app needs at the provider,** because an attacker who runs code in the Pod can use it too. `kubernetes-docs` applies the same rule to two close cases. One is the "minimum permissions required by each service account" in the cluster ([Kubernetes: Service Accounts](https://kubernetes.io/docs/concepts/security/service-accounts/#grant-permissions)). The other is a node's cloud credentials, where it says to "limit permissions given to instance credentials" ([Kubernetes: Securing a Cluster](https://kubernetes.io/docs/tasks/administer-cluster/securing-a-cluster/#restricting-cloud-metadata-api-access)).
- **Allow egress to the provider's endpoints,** because the app's [NetworkPolicy](#networkpolicy) denies what it doesn't list. A NetworkPolicy can name only [Pods, namespaces, and IP blocks](https://kubernetes.io/docs/concepts/services-networking/network-policies/), not a host. Use an `ipBlock` with the ranges and port from the provider's documentation. Those ranges can hold other hosts too, so the rule can allow more than the app needs. An Azure service tag, for example, can cover "the service, but not specific instances of the service" ([Microsoft Learn: Azure service tags overview](https://learn.microsoft.com/en-us/azure/virtual-network/service-tags-overview)). Some plugins have host name rules of their own, outside the NetworkPolicy API, and those can need a DNS rule too ([Cilium's](https://docs.cilium.io/en/stable/security/dns/), for example). Where a provider documents no address ranges, an `ipBlock` can't be limited to that provider. Limiting the traffic then takes something else, such as a plugin with those rules. Untested.

Whether a provider accepts the token is untested.

**Mount any other credential from a [Secret](https://kubernetes.io/docs/reference/kubernetes-api/core/secret-v1/) as a read-only file, in only the container that needs it, never as an environment variable.** An app's environment variables "are often captured for debugging" ([Rory McCune: Kubernetes security fundamentals: Secrets](https://securitylabs.datadoghq.com/articles/kubernetes-security-fundamentals-part-8/)), and can leak "due to crash dumps in logs" ([Kubernetes: Security Checklist](https://kubernetes.io/docs/concepts/security/security-checklist/#secrets)). Mount the whole directory, because a `subPath` mount [doesn't receive updates](https://kubernetes.io/docs/concepts/configuration/secret/#using-secrets-as-files-from-a-pod).

**Keep the value out of Git, in plain or base64 form.** Base64 "is not an encryption method", so a committed manifest gives the Secret to everyone who can read it ([Kubernetes: Good practices for Kubernetes Secrets](https://kubernetes.io/docs/concepts/security/secrets-good-practices/#avoid-sharing-secret-manifests)). The template names a Secret, and doesn't include one.

**Put apps that shouldn't share Secrets in separate namespaces** ([Kubernetes: Good practices for Kubernetes Secrets](https://kubernetes.io/docs/concepts/security/secrets-good-practices/#restrict-access-for-secrets)). Anyone who can create a Pod in a namespace can read any Secret in it.

**Ask the cluster's operator whether encryption at rest is on, and don't depend on it.** By default, etcd holds the value unencrypted. Encryption covers a stolen etcd disk or backup, but a key held on the control plane host doesn't protect against a compromise of that host ([Kubernetes: Encrypting Confidential Data at Rest](https://kubernetes.io/docs/tasks/administer-cluster/encrypt-data/)). It never hides the value from someone the API lets read it.

**Use an external secret store only when your threat model needs its finer access control and auditing,** because it's another system to run and patch ([Rory McCune: Kubernetes security fundamentals: Secrets](https://securitylabs.datadoghq.com/articles/kubernetes-security-fundamentals-part-8/)).

### NetworkPolicy

**Write one [NetworkPolicy](https://kubernetes.io/docs/reference/kubernetes-api/networking/network-policy-v1/) that selects the app's Pods and lists both `Ingress` and `Egress` in `policyTypes`.** Then allow only the app's callers, its own dependencies, and DNS. Start from "default deny", and keep the policy beside the app's manifests, so that you test both together ([Rory McCune: Kubernetes security fundamentals: Networking](https://securitylabs.datadoghq.com/articles/kubernetes-security-fundamentals-part-6/)). `kubernetes-docs` recommends both directions for every workload, and filtering access to the cloud metadata API ([Kubernetes: Security Checklist](https://kubernetes.io/docs/concepts/security/security-checklist/#network-security)).

- **Check every policy that selects the Pods.** Policies "are additive", so this one can't narrow another that allows more ([Kubernetes: Network Policies](https://kubernetes.io/docs/concepts/services-networking/network-policies/#the-two-sorts-of-pod-isolation)).
- **Name the other namespace** with the `kubernetes.io/metadata.name` label, which the control plane sets. Put `namespaceSelector` and `podSelector` in one list item: two items mean "either", not "both" ([Kubernetes: Network Policies](https://kubernetes.io/docs/concepts/services-networking/network-policies/#behavior-of-to-and-from-selectors)).
- **Allow DNS on port 53, over UDP and TCP.** Denying egress blocks it. The label `k8s-app: kube-dns` [matches CoreDNS too](https://kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/#check-if-the-dns-pod-is-running), but a distribution can use another label or namespace. With [NodeLocal DNSCache](https://kubernetes.io/docs/tasks/administer-cluster/nodelocaldns/), lookups can go to an address on the node instead, so ask the operator which address to allow. Some plugins don't match a node's address with an `ipBlock`, so check the plugin's documentation for how to allow it ([Cilium's](https://docs.cilium.io/en/stable/security/policy/layer3/#selecting-pods-or-nodes-with-cidr-ipblock), for example). Untested.
- **Allow the API server only for an app that calls it.** Some plugins don't match a node's address with an `ipBlock`, so check the plugin's documentation for how to allow the API server ([Cilium's](https://docs.cilium.io/en/stable/security/policy/layer3/#selecting-pods-or-nodes-with-cidr-ipblock), for example). Where an `ipBlock` works, ask the operator for the API server's addresses and port, and allow them. If the app still can't connect, add a second rule for the Service's address and port, which the Pod has in `KUBERNETES_SERVICE_HOST` and `KUBERNETES_SERVICE_PORT_HTTPS`. The port can differ from the API server's own, and a plugin can apply the policy [before or after](https://kubernetes.io/docs/concepts/services-networking/network-policies/#behavior-of-to-and-from-selectors) it rewrites the Service's address. Untested.

**Test from another Pod that a blocked connection fails.** Without a network plugin that enforces it, a NetworkPolicy has no effect, and the API server accepts it anyway. `denis-germain` applied a deny-all policy on Flannel's default setup, and it blocked nothing ([Denis Germain: Flannel and NetworkPolicies](https://blog.zwindler.fr/en/2026/03/15/flannel-and-networkpolicies-how-to-add-support-with-cilium-in-cni-chaining-mode/)).

**Don't treat a NetworkPolicy as proof of who is calling.** It selects Pods by label, and labels are rarely access-controlled ([John Howard: NetworkPolicy: the wrong solution to the right problem](https://blog.howardjohn.info/posts/netpol-api/)). A tenant who can edit a Pod's status can also reach another tenant through the API server's proxy ([Rory McCune: Using the API server proxy to bypass network policies](https://raesene.github.io/blog/2026/08/21/api-server-proxy-netpol-bypass/)).

### Images

**Deploy by digest. A fixed version tag, such as `v1.42.0`, is the minimum, and `latest` or no tag is never acceptable.** A registry can move a tag to another image, and a digest always names the same one. `kubernetes-docs` says to "Prefer using the complete sha256 digest" ([Kubernetes: Security Checklist](https://kubernetes.io/docs/concepts/security/security-checklist/#images)), and accepts "a meaningful tag such as `v1.42.0` and/or a digest" ([Kubernetes: Images](https://kubernetes.io/docs/concepts/containers/images/#image-pull-policy)). `rory-mccune` recommends a digest where signatures aren't available, and warns that it changes with every patch ([Rory McCune: PCI Compliance for Kubernetes in detail, Part 3](https://raesene.github.io/blog/2022/10/15/PCI-Kubernetes-Section3-workload-security/)).

Set the digest in the [`images`](https://kubectl.docs.kubernetes.io/references/kustomize/kustomization/images/) field of `kustomization.yaml`, so an update changes one line and leaves the Deployment as it is. When a container doesn't set `imagePullPolicy`, the API server sets it to `IfNotPresent` for a digest or a fixed tag, and to `Always` for `latest` or no tag. It sets the field only when the object is created, so a Deployment moved from `latest` to a digest keeps `Always` until you change it ([Kubernetes: Images](https://kubernetes.io/docs/concepts/containers/images/#imagepullpolicy-defaulting)).

**Use an image with no shell, package manager, or debugging tool, often called distroless.** An image used in production "should not contain shells or debugging utilities" ([Kubernetes: Security Checklist](https://kubernetes.io/docs/concepts/security/security-checklist/#images)). `denis-germain` finds that a non-root distroless image does as well as a user namespace, or better, on everything but a container escape and user IDs shared between Pods ([Denis Germain: Kubernetes UserNamespaces: the overhyped GA feature](https://blog.zwindler.fr/en/2026/04/28/kubernetes-usernamespaces-the-overhyped-ga-feature/)). Keep the security context as well, because an attacker can still run code inside the app's own process.

**Debug such a container with `kubectl debug`,** which adds a temporary container with its own tools to the running Pod:

```shell
kubectl debug -it <pod> --image=<image-with-tools> --target=web --profile=restricted
```

Pod Security admission checks that container too, so `--profile=restricted` matches the level ([Kubernetes: Debug Running Pods](https://kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/#ephemeral-container-permissions)). The person debugging needs three permissions:

- `get`, `list`, and `watch` on `pods`, because the command reads the Pod, and then watches it until the new container starts ([kubernetes/kubernetes: `debug.go` at v1.38.0](https://github.com/kubernetes/kubernetes/blob/bc998a1c03da86cbfa27d4904077a94ac827033f/staging/src/k8s.io/kubectl/pkg/cmd/debug/debug.go#L898))
- `patch` on `pods/ephemeralcontainers`
- `create` on `pods/attach`

Don't grant the last two to the app. Untested.

### Memory limit

**Set `limits.memory` equal to `requests.memory`.** A limit restricts what a compromised workload can take from its node, and one above the request "can expose the whole node to OOM issues" ([Kubernetes: Security Checklist](https://kubernetes.io/docs/concepts/security/security-checklist/#pod-security)). The template's amounts are samples, so measure your own app.

## Coming next

**`defaultUser` on a Secret volume is beta in 1.38 as of 2026-12-29, not yet an opinion.** It sets the owner of the mounted files, for software that refuses a key file it doesn't own. `restricted` rules out the usual fix, an init container that runs `chown` as root ([Kubernetes Blog: A Better Way to Configure File Owner of Volume Files](https://kubernetes.io/blog/2026/12/18/kubernetes-v1-38-atomic-write-volume-user-fields-beta/)). Don't use it while you support an older version. In a test, 1.35 and 1.36 refused the field as unknown, and 1.37 accepted the Pod and dropped the field without an error. This note ends when the field is stable. **Review by 2027-04-30.**

## What was tested

On 2026-12-29, on API servers for 1.35.0, 1.36.2, 1.37.0, and 1.38.0:

- **The manifests:** The template, the RBAC example, and the token fragment inside a whole Pod each passed a strict server-side dry run.
- **The `restricted` level:** A namespace that enforces it admitted the template's Pod, and refused one with no security context. It created a Deployment with no security context, with a warning. It admitted a Pod with a writable root filesystem, an API token, and a `latest` image, so set those three yourself.
- **User namespaces:** The same namespace admitted a Pod with `hostUsers: false` and `runAsUser: 0`.
- **Tokens:** The Pod in the token fragment got its projected token and no API token.
- **RBAC:** The example's account could read `web-settings`, and no other ConfigMap. A user with only `list` on Secrets saw their values. A user with only `get` on `pods/exec` couldn't open a session.

An API server runs no Pods, so everything a kubelet, a container runtime, or a network plugin does is untested. That includes whether an image starts with these settings, and whether a network plugin enforces the policy.

## Sources

- **`kubernetes-docs`:** every section, through its two security checklists and the page for each feature, and credential lifetimes, in Securing a Cluster.
- **`rory-mccune`:** the `restricted` level, low ports, `pods/exec`, Secrets as files, external stores, default deny, the API server's proxy, digests, and what a container doesn't isolate.
- **`denis-germain`:** non-root images first, user namespaces, API tokens, `nodes/proxy`, Flannel, and distroless images.
- **`john-howard`:** workload identity for a cloud or AI provider, beside `kubernetes-docs`, and how a NetworkPolicy identifies a Pod. The first post is about the employer's gateway, and isn't cited on choosing one. Not cited alone against NetworkPolicy, because the employer also sells a service mesh.
- **`kubernetes-blog`:** `defaultUser`, in its 1.38 feature post.
