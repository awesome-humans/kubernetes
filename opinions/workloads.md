---
targets: [kubernetes-1.38]
last-reviewed: 2026-12-30
sources:
  [denis-germain, kostis-kapelonis, kubernetes-blog, kubernetes-docs, learnkube]
---

# Workloads

This opinion is for people deploying apps. Run at least two replicas in a Deployment, and give each container that serves traffic a readiness probe. Handle SIGTERM, and delay it with a `preStop` sleep. Set a disruption budget that leaves room for a drain, and make the pipeline check that each rollout succeeded. Leave out the liveness probe unless the app can hang in a way that only a restart fixes.

Start from [templates/deployment/web.yaml](../templates/deployment/web.yaml), which has the readiness probe, the sleep, and the budget. Everything here is stable in Kubernetes 1.35 to 1.38, except the note under [Coming next](#coming-next). The security context, service accounts, and images belong to [security.md](security.md).

## Opinions

### Workload types

**Use a Deployment, unless the app needs an identity or finishes:**

| The app                                                           | Use         | Main cost                            |
| ----------------------------------------------------------------- | ----------- | ------------------------------------ |
| Runs continuously, and any replica can replace another            | Deployment  | None for a stateless app             |
| Needs a stable name, its own volume for each replica, or an order | StatefulSet | A bad rollout can need manual repair |
| Runs once and finishes                                            | Job         | The work can run twice               |
| Runs on a schedule                                                | CronJob     | A run can be skipped or doubled      |

([Kubernetes: Workload Management](https://kubernetes.io/docs/concepts/workloads/controllers/), [Kubernetes: StatefulSets](https://kubernetes.io/docs/concepts/workloads/controllers/statefulset/#using-statefulsets))

**After a failed StatefulSet rollout, revert the template and delete the broken Pods.** With the default `OrderedReady` policy, reverting alone isn't enough, because the controller waits for the broken Pod to become ready ([Kubernetes: StatefulSets](https://kubernetes.io/docs/concepts/workloads/controllers/statefulset/#forced-rollback)).

### Labels and selectors

**Select only on labels that never change, and never let two workloads share a selector.** A Deployment's selector is immutable, so keep a label such as `app.kubernetes.io/version` out of it ([Kubernetes: Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#label-selector-updates)). "Kubernetes doesn't stop you from overlapping", and the controllers can then conflict ([Kubernetes: Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#creating-a-deployment)).

### Readiness probes

**Define a [`readinessProbe`](https://kubernetes.io/docs/reference/kubernetes-api/core/pod-v1/) on every container that serves traffic.** Without one, the kubelet "always considers the result as `Success`", so a Pod gets traffic, and a rollout moves on, before the app can answer ([Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/#probe-results)). `kostis-kapelonis` calls health probes "an essential part of your Kubernetes deployments" ([Kostis Kapelonis: Kubernetes deployment anti-patterns - part 3](https://octopus.com/blog/kubernetes-antipatterns-3)).

- **Give the probe its own endpoint, with a small response.** `kubernetes-docs` recommends "dedicated health check endpoints that return a minimal response body" ([Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/#http-probes-redirects)).
- **Check a dependency only when every request needs it.** The probe then avoids "directing traffic to Pods that can only respond with error messages" ([Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/#when-should-you-use-a-readiness-probe)).
- **`timeoutSeconds` is 1 by default,** so a response that takes longer than a second counts as a failure ([Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/#configure-probes)).

### Liveness and startup probes

**Leave [`livenessProbe`](https://kubernetes.io/docs/reference/kubernetes-api/core/pod-v1/) out unless the app can hang in a way that only a restart fixes.** Make the app exit on a fatal error instead. A process that crashes on its own does "not necessarily need a liveness probe", because the kubelet restarts it anyway ([Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/#when-should-you-use-a-liveness-probe)). LearnKube's [production checklist](https://learnkube.com/production-best-practices) agrees that the app "should stop on serious errors". A bad liveness probe restarts containers under high load, which leaves more work for the other Pods ([Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/#liveness-probe)).

`kostis-kapelonis` and the same checklist disagree on leaving the probe out, and want health probes on every app. On endpoints, `kubernetes-docs` calls sharing one between both probes "a common pattern" ([Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/#when-should-you-use-a-liveness-probe)). Sharing doesn't fit this opinion, because the readiness probe may check a dependency and the liveness probe never should.

When an app does need one:

- **Never check a dependency in it.** When three services check a slow fourth one this way, Kubernetes restarts all four, although only one has a fault ([Kostis Kapelonis: Kubernetes deployment anti-patterns - part 3](https://octopus.com/blog/kubernetes-antipatterns-3)).
- **Give it an endpoint of its own.** `kostis-kapelonis` lists sharing one with the readiness probe as a pitfall ([Kostis Kapelonis: Kubernetes deployment anti-patterns - part 3](https://octopus.com/blog/kubernetes-antipatterns-3)).
- **Make readiness fail too, and first.** Any fault that fails liveness must also fail readiness, or the Pod keeps getting traffic until it restarts. Only then does a higher `failureThreshold` on liveness help, by making the Pod not ready for a time before the restart ([Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/#when-should-you-use-a-liveness-probe)).
- **Add a [`startupProbe`](https://kubernetes.io/docs/reference/kubernetes-api/core/pod-v1/) on the same endpoint when the app starts slowly.** Slowly means longer than `initialDelaySeconds + failureThreshold × periodSeconds`, which is 30 seconds with the defaults. The other probes wait until it succeeds ([Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/#when-should-you-use-a-startup-probe)). A startup probe that fails restarts the container, so a limit set too low creates a crash loop.

To check the order for a fault that fails both endpoints, such as a full hang, compare two times. Liveness can fail as soon as `periodSeconds` × (`failureThreshold` − 1) after the fault. When `timeoutSeconds` is no longer than `periodSeconds`, readiness can fail as late as `periodSeconds` × `failureThreshold` + `timeoutSeconds`. Keep the first above the second. Both follow from the kubelet's [probe loop](https://github.com/kubernetes/kubernetes/blob/bc998a1c03da86cbfa27d4904077a94ac827033f/pkg/kubelet/prober/worker.go#L191-L212) and [failure count](https://github.com/kubernetes/kubernetes/blob/bc998a1c03da86cbfa27d4904077a94ac827033f/pkg/kubelet/prober/probe_result.go#L85-L96).

With this fragment of a container beside the template's readiness probe, a full hang gives 50 seconds for liveness and 17 for readiness:

```yaml
livenessProbe:
  httpGet:
    path: /livez # Sample value: checks no dependency
    port: http
  periodSeconds: 10
  failureThreshold: 6 # Sample value
startupProbe:
  httpGet:
    path: /livez # The same endpoint as the liveness probe
    port: http
  periodSeconds: 5
  failureThreshold: 24 # Sample value: allows 120 seconds
```

### Graceful shutdown

**Handle SIGTERM in the app.** Finish the requests in progress, close connections, and exit before the grace period ends ([Kubernetes: Termination of Pods](https://kubernetes.io/docs/concepts/workloads/pods/pod-termination/#pod-termination-flow)). The signal goes to process 1. With the shell form of `CMD` or `ENTRYPOINT`, that's the shell and not the app ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices)).

**Add a [`preStop`](https://kubernetes.io/docs/concepts/containers/container-lifecycle-hooks/) sleep to each container that serves traffic.** The app then keeps serving while its endpoints are removed. The kubelet starts to stop the Pod at the same time as the control plane updates its endpoints ([Kubernetes: Termination of Pods](https://kubernetes.io/docs/concepts/workloads/pods/pod-termination/#pod-termination-flow)). Nothing waits for each proxy to catch up, so a Pod that exits at once can still be sent requests ([LearnKube: Graceful shutdown in Kubernetes](https://learnkube.com/graceful-shutdown)).

- **Measure how long the sleep has to be.** The template's 15 seconds is a sample value, from an example in LearnKube's article. The right length depends on the cluster's proxies and load balancers, so test it under load.
- **Count the sleep in [`terminationGracePeriodSeconds`](https://kubernetes.io/docs/reference/kubernetes-api/core/pod-v1/).** The countdown starts before the hook ([Kubernetes: Container Lifecycle Hooks](https://kubernetes.io/docs/concepts/containers/container-lifecycle-hooks/#container-hooks)). The default of 30 seconds leaves the app 15 after a 15-second sleep, so raise it when the slowest request takes longer.
- **The template uses the built-in `sleep` action,** which needs no `sleep` binary in the image ([Kubernetes Enhancement Proposal 3960: Pod lifecycle sleep action](https://www.kubernetes.dev/resources/keps/3960/)). [security.md](security.md#images) recommends an image without a shell or debugging tools.

The kubelet also runs the hook when a liveness or startup probe fails, so the sleep delays that restart too ([Kubernetes: Container Lifecycle Hooks](https://kubernetes.io/docs/concepts/containers/container-lifecycle-hooks/#container-hooks)).

### Rollouts

**Make the pipeline check that each rollout succeeded, and fail when it didn't.** "Just because a container is up, doesn't mean that your application is in a running state" ([Kostis Kapelonis: Kubernetes deployment anti-patterns - part 3](https://octopus.com/blog/kubernetes-antipatterns-3)). A failed rollout doesn't roll back. After [`progressDeadlineSeconds`](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#progress-deadline-seconds), 600 by default, Kubernetes "takes no action on a stalled Deployment other than to report a status condition". `kubectl rollout status` then returns a non-zero exit code ([Kubernetes: Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#failed-deployment)).

**Leave the rollout settings at their defaults.** `kubernetes-blog` warns against "setting default values that are already handled by Kubernetes" ([Kubernetes Blog: Kubernetes Configuration Good Practices](https://kubernetes.io/blog/2025/11/25/configuration-good-practices/)). LearnKube's [production checklist](https://learnkube.com/production-best-practices) disagrees, and sets them explicitly. What the defaults do:

- **[`maxUnavailable` and `maxSurge`](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#rolling-update-deployment) are both 25%.** The first rounds down and the second rounds up. With 2 or 3 replicas, every old Pod stays until a new one is ready. From the fourth replica, up to a quarter of the Pods can be missing during a rollout, and they stay missing while it's stalled.
- **[`minReadySeconds`](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#min-ready-seconds) is 0.** A higher value makes a new Pod count as available only once it's been ready for that long.
- **[`revisionHistoryLimit`](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#revision-history-limit) is 10.** With 0, a rollout "cannot be undone".

**Set `strategy.type: Recreate` only when two versions can't run at once.** It stops every old Pod first, so it causes downtime ([Kubernetes: Managing Workloads](https://kubernetes.io/docs/concepts/workloads/management/#comparing-update-strategies)). A rolling update runs both versions for a while, so each release has to work beside the one before it.

### Replicas

**Run at least two replicas of anything that has to stay up.** The default is one, and then a drain of its node is an outage. `kubernetes-docs` says to replicate for higher availability ([Kubernetes: Disruptions](https://kubernetes.io/docs/concepts/workloads/pods/disruptions/#dealing-with-disruptions)), and LearnKube's [production checklist](https://learnkube.com/production-best-practices) asks for more than one replica.

### Disruption budgets

**Give each app with two or more replicas one [PodDisruptionBudget](https://kubernetes.io/docs/reference/kubernetes-api/policy/pod-disruption-budget-v1/), with `maxUnavailable: 1`, `unhealthyPodEvictionPolicy: AlwaysAllow`, and the workload's own selector.**

- **`maxUnavailable`, not `minAvailable`:** It "automatically responds to changes in the number of replicas" ([Kubernetes: Specifying a Disruption Budget for your Application](https://kubernetes.io/docs/tasks/run-application/configure-pdb/#specifying-a-poddisruptionbudget)).
- **`AlwaysAllow`:** By default, a drain waits for an app whose Pods are crashing to become healthy. `kubernetes-docs` recommends `AlwaysAllow` ([Kubernetes: Disruptions](https://kubernetes.io/docs/concepts/workloads/pods/disruptions/#pod-disruption-budgets)). Keep the default for a critical workload whose unhealthy Pods still need protecting, such as ones that guard data ([Kubernetes Blog: Kubernetes 1.26: Eviction policy for unhealthy pods guarded by PodDisruptionBudgets](https://kubernetes.io/blog/2023/01/06/unhealthy-pod-eviction-policy-for-pdbs/)).

**Never use a budget that leaves no room for an eviction.** The API server accepts each of these:

| Setting                                              | What happens                                                                       |
| ---------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `maxUnavailable: 0`, or `0%`                         | No healthy Pod can be evicted, unless more Pods are healthy than the replica count |
| `minAvailable` equal to the replica count, or `100%` | The same. `minAvailable: 1` with one replica is the common case                    |
| Two budgets that match one Pod                       | Every eviction of that Pod fails, even when both budgets have room                 |
| `IfHealthyBudget`, the default, with crashing Pods   | Evictions fail until enough Pods are healthy                                       |

([Kubernetes: Specifying a Disruption Budget for your Application](https://kubernetes.io/docs/tasks/run-application/configure-pdb/))

**The recommended budget can still block a drain while a Deployment's rollout is stalled with 4 or more replicas.** The rollout has already taken down at least the one Pod that the budget allows, so evicting a healthy old Pod fails. With 2 or 3 replicas, no old Pod is missing, and the budget still has room for one. Unready Pods can go in both cases.

**A budget covers evictions only.** It doesn't limit a rollout, a deleted Pod, or a node that crashes ([Kubernetes: Disruptions](https://kubernetes.io/docs/concepts/workloads/pods/disruptions/#pod-disruption-budgets)). An app with one replica can go without a budget, and accept a short outage ([Kubernetes: Specifying a Disruption Budget for your Application](https://kubernetes.io/docs/tasks/run-application/configure-pdb/#think-about-how-your-application-reacts-to-disruptions)).

### Spreading

**When every node has a zone label, leave [`topologySpreadConstraints`](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/) out, and rely on the scheduler's defaults.** They prefer separate nodes and separate zones ([Kubernetes: Pod Topology Spread Constraints](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/#internal-default-constraints)). To see the labels, run `kubectl get nodes -L topology.kubernetes.io/zone`. If you can't list the nodes, keep the defaults, and ask the cluster's operator.

**When no node has a zone label, add an entry for nodes.** `kubernetes-docs` says to "define your own constraints instead of using the Kubernetes defaults" when nodes aren't expected to have both labels ([Kubernetes: Pod Topology Spread Constraints](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/#internal-default-constraints)). This is a fragment of a Pod's `spec`, and its `labelSelector` has to match the Pod's own labels:

```yaml
topologySpreadConstraints:
  - maxSkew: 1
    topologyKey: kubernetes.io/hostname
    whenUnsatisfiable: ScheduleAnyway
    labelSelector:
      matchLabels:
        app.kubernetes.io/name: web
```

**When only some nodes have a zone label,** see [Kubernetes: Pod Topology Spread Constraints](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/#internal-default-constraints).

**Ask the operator before you add an entry, because it replaces any default constraints that they set.** Those apply only to a Pod that "doesn't define any constraints" ([Kubernetes: Pod Topology Spread Constraints](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/#cluster-level-default-constraints)). An entry replaces the scheduler's own defaults too, and [What was tested](#what-was-tested) shows two ways that loses the spread.

`ScheduleAnyway` is a preference, as the scheduler's defaults are, so two replicas can still share a node. `DoNotSchedule` can leave a Pod pending, which can stall a rollout or a drain ([Kubernetes: Pod Topology Spread Constraints](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/#spread-constraint-definition)).

### Init containers and sidecars

**Use an init container for setup that has to finish before the app starts, and make it safe to run twice.** Kubernetes can run it again, so its code "should be idempotent" ([Kubernetes: Init Containers](https://kubernetes.io/docs/concepts/workloads/pods/init-containers/#detailed-behavior)).

**Declare a long-running helper as a native sidecar: an entry in `initContainers` with `restartPolicy: Always`.** Consider a library or shared infrastructure first ([Kubernetes Blog: Kubernetes Multicontainer Pods: An Overview](https://kubernetes.io/blog/2025/04/22/multi-container-pods-overview/)). Unlike a second entry in `containers`, a sidecar starts before the app and stops after it, and it doesn't keep a Job from completing ([Kubernetes: Sidecar Containers](https://kubernetes.io/docs/concepts/workloads/pods/sidecar-containers/)).

**Add a `startupProbe` to the sidecar when the app needs it at once.** Without one, the app waits only for the sidecar's process to start. `denis-germain` reproduces the failure in a CronJob, and fixes it with the probe ([Denis Germain: Kubernetes 1.29 - sidecar containers - what are they good for?](https://blog.zwindler.fr/en/2024/07/19/kubernetes-1.29-sidecar-containers-what-are-they-good-for/)). A `kubernetes-blog` guest post reaches the same result ([Kubernetes Blog: Start Sidecar First: How To Avoid Snags](https://kubernetes.io/blog/2025/06/03/start-sidecar-first/)). This is a fragment of a Pod's `spec`:

```yaml
initContainers:
  - name: proxy
    image: registry.example.com/proxy # Sample value
    restartPolicy: Always # Makes it a sidecar
    startupProbe: # The app starts once this succeeds
      httpGet:
        path: /readyz # Sample value
        port: 8081
      periodSeconds: 1
      failureThreshold: 30 # Sample value
    securityContext:
      allowPrivilegeEscalation: false
      readOnlyRootFilesystem: true
      capabilities:
        drop: [ALL]
```

Two facts affect the app:

- **A sidecar's readiness probe counts towards the Pod's,** so a helper that fails one can take the app out of its Service ([Kubernetes: Sidecar Containers](https://kubernetes.io/docs/concepts/workloads/pods/sidecar-containers/#sidecar-containers-and-pod-lifecycle)).
- **Sidecars share the Pod's grace period,** so an app that uses all of it leaves them none ([Kubernetes: Termination of Pods](https://kubernetes.io/docs/concepts/workloads/pods/pod-termination/#termination-with-sidecars)).

### Jobs and CronJobs

**Write the work so that it can run twice.** Even with one completion and `restartPolicy: Never`, "the same program may sometimes be started twice" ([Kubernetes: Jobs](https://kubernetes.io/docs/concepts/workloads/controllers/job/#handling-pod-and-container-failures)). A CronJob's Jobs "should be idempotent" too ([Kubernetes: CronJob](https://kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/#job-creation)).

That's the only recommendation here for Jobs and CronJobs. This table says what the other fields do, and isn't advice to set them:

| Field                                                                                                                        | Default                     | What it does                                                               |
| ---------------------------------------------------------------------------------------------------------------------------- | --------------------------- | -------------------------------------------------------------------------- |
| [`activeDeadlineSeconds`](https://kubernetes.io/docs/reference/kubernetes-api/batch/job-v1/#JobSpec), on the Job             | No limit                    | Ends a Job that runs longer, retries included                              |
| [`backoffLimit`](https://kubernetes.io/docs/reference/kubernetes-api/batch/job-v1/#JobSpec)                                  | 6                           | Sets how many retries a Job gets before it fails                           |
| [`podFailurePolicy`](https://kubernetes.io/docs/reference/kubernetes-api/batch/job-v1/#JobSpec), ignoring `DisruptionTarget` | None                        | Stops a drained node from using up a retry. Needs `restartPolicy: Never`   |
| [`ttlSecondsAfterFinished`](https://kubernetes.io/docs/reference/kubernetes-api/batch/job-v1/#JobSpec)                       | Never cleaned up            | Deletes a finished Job. A CronJob has history limits instead               |
| [`timeZone`](https://kubernetes.io/docs/reference/kubernetes-api/batch/cron-job-v1/#CronJobSpec)                             | The controller's local zone | Sets the time zone that the schedule is read in                            |
| [`concurrencyPolicy`](https://kubernetes.io/docs/reference/kubernetes-api/batch/cron-job-v1/#CronJobSpec)                    | `Allow`                     | Decides whether a run can overlap the last. `Forbid` skips the new run     |
| [`startingDeadlineSeconds`](https://kubernetes.io/docs/reference/kubernetes-api/batch/cron-job-v1/#CronJobSpec)              | No deadline                 | Limits how late a run can start. Below 10 seconds, a run might never start |

## Coming next

**[`matchLabelKeys: [pod-template-hash]`](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/#spread-constraint-definition) in a spread constraint is beta in 1.35 to 1.38 as of 2026-12-30, not yet an opinion.** An entry otherwise counts the old version's Pods too, so a rollout skews the spread. With the field, it counts only the new version's. A cluster can turn the field off. This note ends when the field is stable. **Review by 2027-04-30.**

## What was tested

**The manifests, on 2027-01-01,** on API servers for 1.35.0, 1.36.2, 1.37.0, and 1.38.0. The template passed a strict server-side dry run, and so did each fragment here inside the template's Deployment. The spread entry also passed with `matchLabelKeys`.

**Spreading, on 2026-12-30,** with the real scheduler at 1.35.12, 1.36.8, 1.37.4, and 1.38.0. Each case placed two replicas on nodes with no kubelet. One node was much larger than the others, which gave the scheduler a reason to put both replicas there. Each case ran six times, and every version gave the same results:

- **No entry:** the replicas were on separate nodes every time, and in separate zones when every node had a zone label.
- **Only a node entry, in a cluster with zones:** the replicas shared a zone four times of six.
- **A node entry and a zone entry, where no node had a zone label:** both replicas were on one node every time.

**A stalled rollout, on 2026-12-30,** with the real Deployment and disruption controllers at the same four versions as the scheduler, the default rollout settings, and the recommended budget. Every version gave the same results. A StatefulSet wasn't tested.

| Replicas | Old Pods left | Evicting a healthy old Pod |
| -------- | ------------- | -------------------------- |
| 2        | 2             | Allowed                    |
| 3        | 3             | Allowed                    |
| 4        | 3             | Refused                    |
| 8        | 6             | Refused                    |
| 10       | 8             | Refused                    |

**Evictions, on 2026-12-30.** When two budgets matched one Pod, the API servers that ran the manifests refused to evict it, although each budget allowed one. With `maxUnavailable: 0` and the same controllers as the stalled rollout, the API server refused to evict a healthy old Pod until a rollout's extra Pod was healthy.

**Untested, because no container ran:** whether the sleep prevents failed requests and how long it has to be, the delay it adds to a restart, the sidecar's start and stop order, and `kubectl drain` itself.

## Sources

- **`kubernetes-docs`:** every section. It also describes one endpoint shared by the liveness and readiness probes as a common pattern, which this opinion doesn't follow.
- **`kubernetes-blog`:** rollout defaults, the eviction policy for unhealthy Pods, and sidecars.
- **`kostis-kapelonis`:** readiness probes, dependencies in a liveness probe, a separate endpoint for it, and checking that a rollout succeeded. Also the opposing view on leaving liveness out.
- **`denis-germain`:** the startup probe on a sidecar.
- **`learnkube`:** how endpoints are removed during a shutdown, the sample length of the sleep, and which process gets the signal. Its production checklist supports more than one replica and exiting on a fatal error, both beside `kubernetes-docs`. It opposes this opinion on liveness probes and rollout defaults.
