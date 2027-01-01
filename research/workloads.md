---
targets: [kubernetes-1.38]
last-reviewed: 2026-12-30
sources:
  [denis-germain, kostis-kapelonis, kubernetes-blog, kubernetes-docs, learnkube]
---

# Workloads

**Question:** How should somebody deploying an app run it so that it stays up through rollouts, node drains, and its own failures?

This topic is for people deploying apps. Run at least two replicas in a [Deployment](https://kubernetes.io/docs/reference/kubernetes-api/apps/deployment-v1/). Give each container a readiness probe, handle SIGTERM, and delay it with a `preStop` sleep. Check that each rollout succeeded, and set a disruption budget that leaves room for a drain, except while a rollout is stalled with 4 or more replicas. Let the scheduler's defaults prefer separate nodes and zones, when every node has a zone label. Add a spread entry for nodes when none has one. Ask the cluster's operator first, because an entry replaces any default constraints that they set. Leave out the liveness probe unless the app can hang in a way that only a restart fixes.

Every field recommended here is stable in Kubernetes 1.35 to 1.38. [Feature stages](#feature-stages) has the detail, and [What was checked](#what-was-checked) says which claims are untested.

These subjects belong to other topics:

- **Resources:** requests, limits, and autoscaling, including who sets `replicas` when an autoscaler does.
- **Networking:** Services, Gateway API, and NetworkPolicy.
- **Configuration:** Kustomize and Helm.
- **[Security](../opinions/security.md):** the security context, service accounts, Secrets, and images.

## Recommendations in order of importance

`kubernetes-docs`, `kubernetes-blog`, `learnkube`, `kostis-kapelonis`, and `denis-germain` are all citable. `kubernetes-docs` and `kubernetes-blog` come from the same project, so they count as one source.

`learnkube` has two limits here. It's cited for how something works, after a check against `kubernetes-docs`. Its production checklist can also support a recommendation that another unmarked citable source makes, but never alone.

| Rank | Recommendation                                                                                                               | Support                                                                                                           | Suits     |
| ---- | ---------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- | --------- |
| 1    | A readiness probe on every container that serves traffic                                                                     | `kubernetes-docs`, `kostis-kapelonis`, and the `learnkube` checklist                                              | Most apps |
| 2    | Handle SIGTERM, with a `preStop` sleep before it                                                                             | `kubernetes-docs` for the handler. For why the delay is needed, `learnkube` and `kubernetes-docs` on how it works | Most apps |
| 3    | At least two replicas, spread by the scheduler's defaults when every node has a zone label, or by a node entry when none has | `kubernetes-docs`, and the `learnkube` checklist for more than one replica and for spreading                      | Most apps |
| 4    | A budget with `maxUnavailable: 1` and `AlwaysAllow`                                                                          | `kubernetes-docs` and `kubernetes-blog`, and the `learnkube` checklist for having a budget                        | Most apps |
| 5    | A pipeline that checks that the rollout succeeded                                                                            | `kostis-kapelonis`. The command for it is **unsupported**                                                         | Most apps |
| 6    | No liveness probe unless a restart fixes a known hang                                                                        | `kubernetes-docs`, against `kostis-kapelonis` and the `learnkube` checklist                                       | Every app |
| 7    | A Deployment, unless the app needs identity or finishes                                                                      | `kubernetes-docs`                                                                                                 | Every app |
| 8    | A native sidecar with a startup probe for a helper the app needs                                                             | `denis-germain`, `kubernetes-docs`, `kubernetes-blog`                                                             | Some apps |
| 9    | Work that can run twice, in every Job and CronJob                                                                            | `kubernetes-docs`                                                                                                 | Some apps |
| 10   | A selector that never changes, and that no other workload shares                                                             | `kubernetes-docs`                                                                                                 | Every app |

**`maxUnavailable: 0` in a Deployment's rollout is unsupported, so it isn't a recommendation.** Only the `learnkube` checklist makes it, as [Rollouts](#rollouts) describes.

## The manifest

This Deployment and budget hold ranks 1 to 4, for an app that serves requests. Rank 5 belongs in the pipeline. The manifest relies on the scheduler's defaults to spread the Pods, for a cluster where every node has a zone label. [Spreading](#spreading) covers a cluster where some or all nodes lack one. The manifest also leaves out `resources`, because the Resources topic covers them.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  labels:
    app.kubernetes.io/name: web
spec:
  replicas: 2 # Sample value: at least 2
  selector:
    matchLabels:
      app.kubernetes.io/name: web
  template:
    metadata:
      labels:
        app.kubernetes.io/name: web
    spec:
      automountServiceAccountToken: false
      terminationGracePeriodSeconds: 30 # The sleep, plus the time the app needs to finish its requests
      securityContext:
        runAsNonRoot: true
        runAsUser: 10001 # Sample value
        runAsGroup: 10001 # Sample value
        seccompProfile:
          type: RuntimeDefault
      containers:
        - name: web
          image: registry.example.com/web # Sample value
          ports:
            - name: http
              containerPort: 8080
          readinessProbe:
            httpGet:
              path: /readyz # Sample value
              port: http
            periodSeconds: 5
            timeoutSeconds: 2 # Sample value
          lifecycle:
            preStop:
              sleep:
                seconds: 15 # Sample value: measure how long your cluster needs
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities:
              drop: [ALL]
---
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: web
spec:
  maxUnavailable: 1
  unhealthyPodEvictionPolicy: AlwaysAllow
  selector:
    matchLabels:
      app.kubernetes.io/name: web
```

**Checked 2026-12-30:** it passes a strict server-side dry run on Kubernetes 1.35.0, 1.36.2, 1.37.0, and 1.38.0, in a namespace that enforces the `restricted` Pod Security level.

## Probes

### Readiness

**Define a [`readinessProbe`](https://kubernetes.io/docs/reference/kubernetes-api/core/pod-v1/) on every container that serves traffic.** Without one, the kubelet "always considers the result as `Success`", so a Pod gets traffic, and a rollout moves on, before the app can answer ([Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/#probe-results)). `learnkube` lists probes in its production checklist ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices), 2026-05-06). `kostis-kapelonis` calls them "an essential part of your Kubernetes deployments" ([Kostis Kapelonis: Kubernetes deployment anti-patterns - part 3](https://octopus.com/blog/kubernetes-antipatterns-3), 2025-03-17).

**Check that this Pod can do its own work, at a dedicated endpoint with a small response.** `kubernetes-docs` says to "use dedicated health check endpoints that return a minimal response body" ([Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/#http-probes-redirects)). `kostis-kapelonis` warns against "too complex health checks with unpredictable timings". Raise `timeoutSeconds` from its default of 1 second if the endpoint can be slower than that under load.

**The sources disagree on checking a dependency in the readiness probe:**

| Position                                             | Who holds it                                                                                                                                  | Standing   |
| ---------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- | ---------- |
| Check each back-end service the app strictly needs   | [`kubernetes-docs`](https://kubernetes.io/docs/concepts/workloads/pods/probes/#when-should-you-use-a-readiness-probe)                         | Citable    |
| Leaving external services out is a pitfall           | [`kostis-kapelonis`](https://octopus.com/blog/kubernetes-antipatterns-3)                                                                      | Citable    |
| Be "very conservative" about failing on a shared one | [`colin-breck`](https://blog.colinbreck.com/kubernetes-liveness-and-readiness-probes-how-to-avoid-shooting-yourself-in-the-foot/), 2018-11-04 | Watch list |
| Don't check external dependencies at all             | [Henning Jacobs: Liveness Probes are Dangerous](https://srcco.de/posts/kubernetes-liveness-probes-are-dangerous.html), 2019-09-28             | Unvetted   |

Every replica shares the dependency, so one slow database can make every Pod unready at the same moment, and the Service then has no ready backend. No citable source describes that failure for readiness. The rule that fits the citable sources is narrow: include a dependency only when every request fails without it. The warning about a shared dependency rests on the last two rows, so it's **unsupported**.

### Liveness

**Leave [`livenessProbe`](https://kubernetes.io/docs/reference/kubernetes-api/core/pod-v1/) out unless the app can hang in a way that only a restart fixes.** Make the app exit on a fatal error instead. A process that crashes on its own does "not necessarily need a liveness probe", because the kubelet restarts it anyway ([Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/#when-should-you-use-a-liveness-probe)). `learnkube` agrees that the app "should stop on serious errors and let the kubelet restart it" ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices)).

A bad liveness probe makes an overload worse. `kubernetes-docs` lists the effects: containers restarted under high load, failed requests, and more work for the Pods that are left ([Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/#liveness-probe)).

**Never check a dependency in a liveness probe.** `kostis-kapelonis` works through the failure: three services check a slow authentication service, and Kubernetes restarts all four although only one has a fault ([Kostis Kapelonis: Kubernetes deployment anti-patterns - part 3](https://octopus.com/blog/kubernetes-antipatterns-3)). `kubernetes-docs` puts the dependency check in readiness, and has liveness pass "when the app itself is healthy".

When an app does need one, make sure that readiness fails first, so that the Pod stops getting traffic before it restarts. Liveness can fail as soon as `periodSeconds` × (`failureThreshold` − 1) after a hang. When `timeoutSeconds` is no longer than `periodSeconds`, readiness can fail as late as `periodSeconds` × `failureThreshold` + `timeoutSeconds`. Keep the first figure above the second. That follows from the kubelet's [probe loop](https://github.com/kubernetes/kubernetes/blob/v1.38.0/pkg/kubelet/prober/worker.go#L191-L212) and [failure count](https://github.com/kubernetes/kubernetes/blob/v1.38.0/pkg/kubelet/prober/probe_result.go#L85-L96) at v1.38.0. In the samples here, that's 50 seconds for liveness, and 17 for readiness with its default threshold of 3. This fragment of a container, with a [startup probe](#startup) for a slow start, passed the dry run inside the manifest above:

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

Two points divide the sources:

- **Whether every app needs one:** `kostis-kapelonis` says that all applications should have health probes, and the `learnkube` checklist has an item that names all three. `kubernetes-docs` makes liveness optional. Henning Jacobs, who is unvetted, says to avoid it without a clear use case.
- **Whether both probes can share an endpoint:** `kostis-kapelonis` lists sharing one as a pitfall. `kubernetes-docs` calls "the same low-cost HTTP endpoint", with a higher `failureThreshold`, a common pattern. Separate endpoints satisfy both, and are the only choice once readiness checks a dependency.

### Startup

**Add a [`startupProbe`](https://kubernetes.io/docs/reference/kubernetes-api/core/pod-v1/) when the app has a liveness probe and starts slowly.** The other probes wait until it succeeds. `kubernetes-docs` says to use one when startup takes longer than `initialDelaySeconds + failureThreshold × periodSeconds`, which is 30 seconds with the defaults ([Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/#when-should-you-use-a-startup-probe)).

An app with only a readiness probe doesn't need one, because an unready container isn't restarted. A startup probe that fails does restart the container, so a limit set too low creates a crash loop.

## Graceful shutdown

**Handle SIGTERM in the app.** Finish the requests in progress, close connections, and exit before the grace period ends. `kubernetes-docs` says that a Pod that shuts down slowly should "start terminating and finish processing open connections" ([Kubernetes: Termination of Pods](https://kubernetes.io/docs/concepts/workloads/pods/pod-termination/#pod-termination-flow)). The signal goes to process 1. With the shell form of `CMD` or `ENTRYPOINT`, that's the shell and not the app ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices)).

**Add a [`preStop`](https://kubernetes.io/docs/concepts/containers/container-lifecycle-hooks/) sleep, so that the app keeps serving while its endpoints are removed.** Two things start together when a Pod is deleted. The kubelet begins to stop the container, and "at the same time" the control plane updates the Pod's endpoints ([Kubernetes: Termination of Pods](https://kubernetes.io/docs/concepts/workloads/pods/pod-termination/#pod-termination-flow)). Nothing waits for each proxy to catch up, so a Pod that exits at once can still be sent requests ([LearnKube: Graceful shutdown in Kubernetes](https://learnkube.com/graceful-shutdown), 2024-04).

`kubernetes-docs` confirms that the two run at the same time, and doesn't describe the lag. The [enhancement proposal for the sleep action](https://www.kubernetes.dev/resources/keps/3960/), a reference, gives the same reason: a user sleeps in `preStop` to "let the Endpoint Controller remove the pod first".

- **Use the built-in `sleep` action,** which needs no `sleep` binary in the image ([Kubernetes Enhancement Proposal 3960: Pod lifecycle sleep action](https://www.kubernetes.dev/resources/keps/3960/)). An `exec` hook fails in the image without a shell that [opinions/security.md](../opinions/security.md) recommends.
- **Count the sleep in `terminationGracePeriodSeconds`.** The countdown starts before the hook, so the default of 30 seconds leaves 15 for the app after a 15-second sleep. Raise it when the slowest request takes longer.
- **A long wait has a cost.** Pods that are slow to stop stay beside the new ones during a rollout, and use resources ([LearnKube: Graceful shutdown in Kubernetes](https://learnkube.com/graceful-shutdown)).
- **The sleep doesn't replace the signal handler.** SIGTERM still arrives after it.

**The 15 seconds is a sample value, not a rule.** It comes from an example in `learnkube`, which says to raise it if a component takes longer. `kubernetes-docs` gives no number. [Gruntwork](https://www.gruntwork.io/blog/delaying-shutdown-to-wait-for-pod-deletion-propagation), which is unvetted, uses 5 seconds, and quotes a recommendation of 5 to 10. The right value depends on the cluster's proxies and load balancers, so measure it under load.

Two mistakes to check for:

- **A hook as long as the grace period.** The API server refuses a sleep of 45 seconds with a 30-second grace period, but accepts a sleep of 30. The app then has almost no time after SIGTERM: `kubernetes-docs` describes a one-off extension of 2 seconds. `learnkube` says that SIGTERM is never sent in this case. Follow `kubernetes-docs`, and leave time to spare.
- **The example in the official tutorial.** [Explore Termination Behavior for Pods And Their Endpoints](https://kubernetes.io/docs/tutorials/services/pods-and-endpoint-termination-flow/) writes `sleep: 180`, and every supported version refuses it. The field is `sleep.seconds`.

The kubelet also runs the hook when a liveness or startup probe fails ([Kubernetes: Container Lifecycle Hooks](https://kubernetes.io/docs/concepts/containers/container-lifecycle-hooks/#container-hooks)). The sleep therefore delays that restart by its own length.

## Rollouts

**Make the pipeline check that the rollout succeeded, and fail when it didn't.** A failed rollout doesn't roll back. After [`progressDeadlineSeconds`](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#progress-deadline-seconds), 600 by default, "Kubernetes takes no action on a stalled Deployment other than to report a status condition" ([Kubernetes: Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#failed-deployment)).

`kostis-kapelonis` makes the case for the check. The check has to be automatic, and part of the deployment: "Just because a container is up, doesn't mean that your application is in a running state" ([Kostis Kapelonis: Kubernetes deployment anti-patterns - part 3](https://octopus.com/blog/kubernetes-antipatterns-3)). That post uses metrics, which find more than readiness does.

`kubectl rollout status` is the smallest version of the check. `kubernetes-docs` uses it to watch a rollout, and says that it returns a non-zero exit code after the deadline ([Kubernetes: Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#failed-deployment)). Neither source names the command as a pipeline step, so using it for the check is **unsupported**. The check itself, and what the command returns, are both sourced.

**A failed rollout keeps most of the old Pods, but not always all of them.** The Deployment can take down as many as `maxUnavailable` allows before the new Pods are ready, and the default of 25% rounds down. With 2 or 3 replicas that's none, so every old Pod stays. With 4 replicas, 3 stay. With 8, 6 stay. The real Deployment controller gave these counts, as [What was checked](#what-was-checked) describes. The rest stay down while the rollout is stalled.

**With 4 or more replicas, a stalled rollout can also block a drain.** The missing Pods use up the [disruption budget](#disruption-budgets), so no healthy old Pod can be evicted while the rollout is stalled.

**Leave the rollout settings at their defaults.** `maxUnavailable` and `maxSurge` are both 25%. The first rounds down, and the second rounds up, so a Deployment with two or three replicas already adds a Pod before it removes one. From the fourth replica, up to a quarter of the Pods can be missing during a rollout ([Kubernetes: Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#rolling-update-deployment)).

`kubernetes-blog` warns against "setting default values that are already handled by Kubernetes" ([Kubernetes Blog: Kubernetes Configuration Good Practices](https://kubernetes.io/blog/2025/11/25/configuration-good-practices/), 2025-11-25). The `learnkube` checklist disagrees, and says that production manifests should set the rollout fields explicitly. The manifest above follows `kubernetes-blog`, because the checklist can't support a recommendation alone.

**Setting `maxUnavailable: 0` is unsupported.** It keeps full capacity at any replica count, and costs room in the cluster for the extra Pods. Only the `learnkube` checklist gives it for a Deployment. These places were searched for a second source on 2026-12-30:

- **`kubernetes-docs` and `kubernetes-blog`:** every page. The only match for a rollout is a 2022 post, and it's about a DaemonSet.
- **`kostis-kapelonis`, `denis-germain`, `robert-wimmer`, and `john-howard`:** the posts found from their author pages and sitemaps. A few pages didn't load. The other sources on the roster weren't searched.

**`minReadySeconds` is a fact, not a recommendation.** The Deployment counts a new Pod as available only once it's been ready for that long, and the default is 0 ([Kubernetes: Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#min-ready-seconds)). It slows the rollout, and doesn't delay traffic to the Pod ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices)). No source gives a value for a Deployment.

**Use `type: Recreate` when two versions can't run at once.** It stops every old Pod first, so it causes downtime. `kubernetes-docs` lists it as best for "Incompatible versions" ([Kubernetes: Managing Workloads](https://kubernetes.io/docs/concepts/workloads/management/#comparing-update-strategies)), and the `learnkube` checklist agrees. A rolling update runs both versions for a while, so each release has to work beside the one before it.

**Leave `revisionHistoryLimit` at its default of 10.** With 0, "a new Deployment rollout cannot be undone" ([Kubernetes: Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#revision-history-limit)). A [LearnKube article](https://learnkube.com/kubernetes-rollbacks) recommends 0, to keep the cluster and Git in step, but no other source does.

## Replicas, budgets, and spreading

### Replicas

**Run at least two replicas of anything that has to stay up.** The default is one, and then every drain is an outage. Run three when one Pod can't take the whole load, because a drain or a node failure leaves two replicas with one. `kubernetes-docs` says to replicate for higher availability ([Kubernetes: Disruptions](https://kubernetes.io/docs/concepts/workloads/pods/disruptions/#dealing-with-disruptions)), and the `learnkube` checklist has "More than one replica is running" as an item. The rule for three is arithmetic, and no source states it, so it's **unsupported**.

### Disruption budgets

**Give each app with two or more replicas a [PodDisruptionBudget](https://kubernetes.io/docs/reference/kubernetes-api/policy/pod-disruption-budget-v1/) with `maxUnavailable: 1` and `unhealthyPodEvictionPolicy: AlwaysAllow`.**

- **`maxUnavailable`, not `minAvailable`:** `kubernetes-docs` recommends it because it "automatically responds to changes in the number of replicas" ([Kubernetes: Specifying a Disruption Budget for your Application](https://kubernetes.io/docs/tasks/run-application/configure-pdb/#specifying-a-poddisruptionbudget)). The `learnkube` checklist agrees that it "can be easier to understand".
- **`AlwaysAllow`:** By default, a drain waits for an app whose Pods are crashing to become healthy. `kubernetes-docs` recommends `AlwaysAllow` ([Kubernetes: Disruptions](https://kubernetes.io/docs/concepts/workloads/pods/disruptions/#pod-disruption-budgets)). `kubernetes-blog` thinks it "will often be a better choice", but not for a critical workload whose unhealthy Pods still guard data ([Kubernetes Blog: Kubernetes 1.26: Eviction policy for unhealthy pods guarded by PodDisruptionBudgets](https://kubernetes.io/blog/2023/01/06/unhealthy-pod-eviction-policy-for-pdbs/), 2023-01-06).

**These settings can block a drain.** The API server accepts all of them:

| Setting                                              | What happens                                                                                                |
| ---------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| `maxUnavailable: 0`, or `0%`                         | No healthy Pod can be evicted unless more Pods are healthy than the replica count. A drain waits until then |
| `minAvailable` equal to the replica count, or `100%` | The same. `minAvailable: 1` with one replica is the common case                                             |
| Two budgets that match one Pod                       | Every eviction fails with a 500 error, even when both budgets have room                                     |
| `IfHealthyBudget`, the default, with crashing Pods   | Evictions fail with a 429 error until enough Pods are healthy                                               |

The first two rows rest on `kubernetes-docs`, which says that such a drain "never completes" ([Kubernetes: Specifying a Disruption Budget for your Application](https://kubernetes.io/docs/tasks/run-application/configure-pdb/#specifying-a-poddisruptionbudget)). The last two were also tested, as [What was checked](#what-was-checked) describes.

Two things qualify the first two rows. `AlwaysAllow` lets a running Pod that isn't healthy go, whatever the budget says ([Kubernetes: Specifying a Disruption Budget for your Application](https://kubernetes.io/docs/tasks/run-application/configure-pdb/#unhealthy-pod-eviction-policy)). An extra healthy Pod, such as one that a rollout adds, also leaves room for an eviction. Both happened in a test with `maxUnavailable: 0`.

**The recommended budget can block a drain too, while a rollout is stalled.** In a Deployment with 4 or more replicas, the failed rollout has already taken down at least the one Pod that the budget allows. Evicting a healthy old Pod then fails with a 429 error. `AlwaysAllow` still lets unready Pods go. In a Deployment with 2 or 3 replicas, no old Pod is missing, so the budget still has room for one. The real controllers gave these results. A StatefulSet wasn't tested, and `kubectl drain` itself wasn't run.

**A budget covers evictions only.** It doesn't limit a rollout, a scale-down, a deleted Pod, or a node that crashes. For one replica, skip the budget and accept a short outage, which is the first solution that `kubernetes-docs` gives.

### Spreading

**When every node has a zone label, leave [`topologySpreadConstraints`](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/) out, and rely on the scheduler's defaults.** They prefer separate nodes and separate zones ([Kubernetes: Pod Topology Spread Constraints](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/#internal-default-constraints)). `kubernetes-docs` says that Kubernetes "automatically spreads the Pods" of a Deployment across nodes ([Kubernetes: Running in multiple zones](https://kubernetes.io/docs/setup/best-practices/multiple-zones/#node-behavior)). `kubectl get nodes -L topology.kubernetes.io/zone` lists the labels. If you can't list the nodes, keep the defaults, and ask the cluster's operator.

**Ask the operator before you add an entry, because it replaces any default constraints that they set.** Those apply only to a Pod that "doesn't define any constraints" ([Kubernetes: Pod Topology Spread Constraints](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/#cluster-level-default-constraints)).

**When no node has a zone label, add an entry for nodes.** `kubernetes-docs` says to "define your own constraints instead of using the Kubernetes defaults" when nodes aren't expected to have both labels ([Kubernetes: Pod Topology Spread Constraints](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/#internal-default-constraints)). With no zone labels, this entry does that:

```yaml
topologySpreadConstraints:
  - maxSkew: 1
    topologyKey: kubernetes.io/hostname
    whenUnsatisfiable: ScheduleAnyway
    labelSelector:
      matchLabels:
        app.kubernetes.io/name: web
```

The `learnkube` checklist asks for replicas on different nodes and, if possible, different zones. It accepts either entries on each workload or a cluster default ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices)).

**When only some nodes have a zone label, no citable source picks an entry.** The opinion links the [`kubernetes-docs` section](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/#internal-default-constraints) and says nothing more. That section still advises against the defaults here. In the test, the defaults put both replicas on unlabelled nodes every time, so nothing separated those two by zone. An entry for nodes alone put one replica on a labelled node and one on an unlabelled node, and it has no preference for separate zones. Entries for nodes and zones together never used an unlabelled node.

**Any entry replaces all the defaults.** A test with the real scheduler showed two ways to lose the spread on every supported version, as [What was checked](#what-was-checked) describes:

- **Only a node entry, in a cluster with zones:** two replicas shared a zone in four runs of six. With the defaults, they never did.
- **A node entry and a zone entry, where no node has a zone label:** both replicas landed on one node every time. The scheduler gives no spreading score to a node that lacks any of the labels that a Pod's own entries name. This is in the [scoring code at v1.38.0](https://github.com/kubernetes/kubernetes/blob/v1.38.0/pkg/scheduler/framework/plugins/podtopologyspread/scoring.go#L139-L142).

With no zone labels, the defaults separated the nodes in the test too, because the code makes an exception for them. The node entry follows `kubernetes-docs`, which doesn't describe that exception.

- **`ScheduleAnyway` is a preference, as the defaults are.** Two replicas can still share a node. `DoNotSchedule` refuses a node that would take the skew over `maxSkew`, counted across the eligible domains. That doesn't guarantee separate nodes or zones: with one eligible domain and the default `minDomains` of 1, every replica can go there ([Kubernetes: Pod Topology Spread Constraints](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/#spread-constraint-definition)). It also leaves a Pod pending when a zone is full, which can stall a rollout or a drain.
- **Match `labelSelector` to the Pod's own labels.** The API server accepts a selector that matches nothing, and the constraint then does nothing useful.
- **Rollouts skew the spread.** An entry counts the old version's Pods too. `matchLabelKeys` fixes that, but it's beta, as [Coming next](#coming-next) describes.

## Init containers and sidecars

**Use an init container for setup that has to finish before the app starts, and make it safe to run twice.** Kubernetes can run it again, so its code "should be idempotent" ([Kubernetes: Init Containers](https://kubernetes.io/docs/concepts/workloads/pods/init-containers/#detailed-behavior)). A regular init container can't have probes or a `preStop` hook.

**Run a database migration as a Job, not an init container.** An init container runs once for each Pod, so several replicas run the migration at the same time. `kubernetes-blog` holds both views: one post gives migration as a use for a Job ([Kubernetes Blog: Kubernetes Configuration Good Practices](https://kubernetes.io/blog/2025/11/25/configuration-good-practices/)), and another lists it for an init container ([Kubernetes Blog: Kubernetes Multicontainer Pods: An Overview](https://kubernetes.io/blog/2025/04/22/multi-container-pods-overview/), 2025-04-22). `kostis-kapelonis` gives the same reason in [a 2023 post](https://octopus.com/blog/database-migrations-kubernetes-microservices), but it's outside what the source note allows citing. The choice is therefore **unsupported**.

**Declare a long-running helper as a native sidecar: an entry in `initContainers` with `restartPolicy: Always`.** It then has an order that a second entry in `containers` doesn't:

- **Startup:** The sidecar starts first. The app waits only for its process, not for its readiness probe, so add a `startupProbe` when the app needs the sidecar at once. `denis-germain` reproduces that failure in a CronJob, and fixes it with the startup probe ([Denis Germain: Kubernetes 1.29 - sidecar containers - what are they good for?](https://blog.zwindler.fr/en/2024/07/19/kubernetes-1.29-sidecar-containers-what-are-they-good-for/), 2024-07-19). A guest post on `kubernetes-blog` reaches the same result ([Kubernetes Blog: Start Sidecar First: How To Avoid Snags](https://kubernetes.io/blog/2025/06/03/start-sidecar-first/), 2025-06-03).
- **Shutdown:** The kubelet stops sidecars after the app, in reverse order. They share the Pod's grace period, so an app that uses all of it leaves them none ([Kubernetes: Termination of Pods](https://kubernetes.io/docs/concepts/workloads/pods/pod-termination/#termination-with-sidecars)).
- **Jobs:** A sidecar doesn't stop a Job from completing ([Kubernetes: Sidecar Containers](https://kubernetes.io/docs/concepts/workloads/pods/sidecar-containers/#jobs-with-sidecar-containers)).

A sidecar's readiness probe counts towards the Pod's, so a helper that fails can take the app out of its Service ([Kubernetes: Sidecar Containers](https://kubernetes.io/docs/concepts/workloads/pods/sidecar-containers/#sidecar-containers-and-pod-lifecycle)). `kubernetes-blog` says to consider a library or shared infrastructure before a sidecar ([Kubernetes Blog: Kubernetes Multicontainer Pods: An Overview](https://kubernetes.io/blog/2025/04/22/multi-container-pods-overview/)).

## Which workload type to choose

| The app                                                           | Use         | Main cost                            |
| ----------------------------------------------------------------- | ----------- | ------------------------------------ |
| Runs continuously, and any replica can replace another            | Deployment  | None for a stateless app             |
| Needs a stable name, its own volume for each replica, or an order | StatefulSet | A bad rollout can need manual repair |
| Runs once and finishes                                            | Job         | The work can run twice               |
| Runs on a schedule                                                | CronJob     | A run can be skipped or doubled      |

`kubernetes-docs` is the only source for these choices ([Kubernetes: Workload Management](https://kubernetes.io/docs/concepts/workloads/controllers/), [Kubernetes: StatefulSets](https://kubernetes.io/docs/concepts/workloads/controllers/statefulset/#using-statefulsets)). A DaemonSet runs one Pod on each node, which is usually the cluster operator's job.

**After a failed StatefulSet rollout, revert the template and delete the broken Pods.** Reverting alone isn't enough with the default `OrderedReady` policy, because the controller waits for the broken Pod ([Kubernetes: StatefulSets](https://kubernetes.io/docs/concepts/workloads/controllers/statefulset/#forced-rollback)).

### Jobs and CronJobs

**Write the work so that it can run twice.** Even with one completion and `restartPolicy: Never`, "the same program may sometimes be started twice" ([Kubernetes: Jobs](https://kubernetes.io/docs/concepts/workloads/controllers/job/#handling-pod-and-container-failures)). `kubernetes-docs` says that a CronJob's Jobs "should be idempotent" ([Kubernetes: CronJob](https://kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/#job-creation)).

That's the only recommendation here for Jobs and CronJobs. `kubernetes-docs` describes the fields below, and these are facts about them, not advice to set them:

| Field                                                                                                                        | Default                     | What it does                                                                    |
| ---------------------------------------------------------------------------------------------------------------------------- | --------------------------- | ------------------------------------------------------------------------------- |
| [`activeDeadlineSeconds`](https://kubernetes.io/docs/reference/kubernetes-api/batch/job-v1/#JobSpec), on the Job             | No limit                    | Ends a Job that runs longer, retries included                                   |
| [`backoffLimit`](https://kubernetes.io/docs/reference/kubernetes-api/batch/job-v1/#JobSpec)                                  | 6                           | Sets how many retries a Job gets before it fails                                |
| [`podFailurePolicy`](https://kubernetes.io/docs/reference/kubernetes-api/batch/job-v1/#JobSpec), ignoring `DisruptionTarget` | None                        | Stops a drained node from using up a retry                                      |
| [`ttlSecondsAfterFinished`](https://kubernetes.io/docs/reference/kubernetes-api/batch/job-v1/#JobSpec)                       | Never cleaned up            | Deletes a finished Job. A CronJob has history limits instead                    |
| [`timeZone`](https://kubernetes.io/docs/reference/kubernetes-api/batch/cron-job-v1/#CronJobSpec)                             | The controller's local zone | Sets the time zone that the schedule is read in                                 |
| [`concurrencyPolicy`](https://kubernetes.io/docs/reference/kubernetes-api/batch/cron-job-v1/#CronJobSpec)                    | `Allow`                     | Decides whether a run can overlap the one before it. `Forbid` skips the new run |
| [`startingDeadlineSeconds`](https://kubernetes.io/docs/reference/kubernetes-api/batch/cron-job-v1/#CronJobSpec)              | No deadline                 | Limits how late a run can start. Below 10 seconds, a run might never start      |

**A CronJob recovers from more than 100 missed schedules on every supported version.** It starts the most recent one, and records a `TooManyMissedTimes` warning. `startingDeadlineSeconds` changes which schedules count: only those inside its window. A window that holds over 100 still gives the warning ([Kubernetes: CronJob](https://kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/#job-creation)).

The documentation for 1.35 and 1.36 is wrong here. It says that the controller "does not start the Job and logs the error" ([Kubernetes 1.36: CronJob](https://v1-36.docs.kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/#job-creation)). The [controller's code at v1.36.8](https://github.com/kubernetes/kubernetes/blob/v1.36.8/pkg/controller/cronjob/utils.go#L210-L223) starts it, and so did both versions in a test.

This CronJob shows where the fields go, with a sidecar that has a startup probe. It isn't advice to set each one. It leaves out `resources` too:

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: report
spec:
  schedule: "0 3 * * *" # Sample value
  timeZone: Etc/UTC
  startingDeadlineSeconds: 3600 # Sample value: how late a run is still useful
  jobTemplate:
    spec:
      backoffLimit: 3 # Sample value
      activeDeadlineSeconds: 1800 # Sample value: the longest a run can take, retries included
      podFailurePolicy:
        rules:
          - action: Ignore # A drained node doesn't use up a retry
            onPodConditions:
              - type: DisruptionTarget
      template:
        spec:
          restartPolicy: Never # podFailurePolicy needs it
          automountServiceAccountToken: false
          securityContext:
            runAsNonRoot: true
            runAsUser: 10001 # Sample value
            runAsGroup: 10001 # Sample value
            seccompProfile:
              type: RuntimeDefault
          initContainers:
            - name: proxy # A sidecar, because of its restartPolicy
              image: registry.example.com/proxy # Sample value
              restartPolicy: Always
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
          containers:
            - name: report
              image: registry.example.com/report # Sample value
              securityContext:
                allowPrivilegeEscalation: false
                readOnlyRootFilesystem: true
                capabilities:
                  drop: [ALL]
```

**Checked 2026-12-30:** it passes the same dry run on the same four versions.

## Labels and selectors

**Select on `app.kubernetes.io/name`, plus `app.kubernetes.io/instance` when a namespace holds the app more than once.** Put the other [recommended labels](https://kubernetes.io/docs/concepts/overview/working-with-objects/common-labels/) in metadata only. A Deployment's selector is immutable, so a label that changes, such as `app.kubernetes.io/version`, can't be in it ([Kubernetes: Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#label-selector-updates)). `kubernetes-docs` defines the labels, and which of them to select on is this topic's own reading, so it's **unsupported**.

**Never let two workloads share a selector.** "Kubernetes doesn't stop you from overlapping", and the controllers can then conflict ([Kubernetes: Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#creating-a-deployment)). Use the same selector in the budget, and in any spread constraints.

## Feature stages

Read on 2026-12-30 in the feature gate tables for [1.35](https://v1-35.docs.kubernetes.io/docs/reference/command-line-tools-reference/feature-gates/), [1.36](https://v1-36.docs.kubernetes.io/docs/reference/command-line-tools-reference/feature-gates/), [1.37](https://v1-37.docs.kubernetes.io/docs/reference/command-line-tools-reference/feature-gates/), and [1.38](https://kubernetes.io/docs/reference/command-line-tools-reference/feature-gates/), and in the [removed gates](https://kubernetes.io/docs/reference/command-line-tools-reference/feature-gates-removed/).

| Feature                                 | Stable since | 1.35 to 1.38                                                                                                       |
| --------------------------------------- | ------------ | ------------------------------------------------------------------------------------------------------------------ |
| `preStop` with `sleep`                  | 1.34         | Stable ([KEP-3960](https://www.kubernetes.dev/resources/keps/3960/))                                               |
| Native sidecars                         | 1.33         | Stable ([KEP-753](https://www.kubernetes.dev/resources/keps/753/))                                                 |
| `unhealthyPodEvictionPolicy`            | 1.31         | Stable ([KEP-3017](https://www.kubernetes.dev/resources/keps/3017/))                                               |
| `podFailurePolicy`                      | 1.31         | Stable ([KEP-3329](https://www.kubernetes.dev/resources/keps/3329/))                                               |
| `timeZone` on a CronJob                 | 1.27         | Stable                                                                                                             |
| `matchLabelKeys` in a spread constraint | Not yet      | Beta, and on by default                                                                                            |
| `maxUnavailable` on a StatefulSet       | Not yet      | Beta. On in 1.35.0 to 1.35.3, off from 1.35.4 and in 1.36, and on again from 1.37                                  |
| `lifecycle.stopSignal`                  | Not yet      | Alpha until 1.37, and beta and on by default in 1.38 ([KEP-4960](https://www.kubernetes.dev/resources/keps/4960/)) |
| EvictionRequest API                     | Not yet      | Alpha and off by default in 1.38, and absent before ([KEP-4563](https://www.kubernetes.dev/resources/keps/4563/))  |

### Coming next

None of these is an opinion yet, as of 2026-12-30:

- **`matchLabelKeys: [pod-template-hash]`** makes a spread constraint count only the new version's Pods. It's beta in every supported version, and a cluster can turn it off. The entry in [Spreading](#spreading) passed the dry run on all four versions with it added.
- **The EvictionRequest API** lets an app start a replacement before a drained Pod stops. It's alpha in 1.38, behind the `EvictionRequestAPI` feature gate, and `kubectl drain` doesn't use it ([Kubernetes: Safely Drain a Node](https://kubernetes.io/docs/tasks/administer-cluster/safely-drain-node/#evictionrequest-api)).

## What was checked

**The dry run, on 2026-12-30.** It used the approach of `just dry-run-templates`: an API server for each version, started for the test and stopped after it. The versions were 1.35.0, 1.36.2, 1.37.0, and 1.38.0, and all four gave the same results. Each manifest here was run again on all four versions after it last changed, including the node entry with `matchLabelKeys`.

| Manifest                                                                                                      | Result on all four versions                                                |
| ------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| The Deployment and budget, and the CronJob                                                                    | Accepted, with no warning                                                  |
| The Deployment with the node entry, with a node and a zone entry, or with the node entry and `matchLabelKeys` | Accepted, with no warning                                                  |
| The Deployment with the liveness and startup probes                                                           | Accepted, with no warning                                                  |
| The budget with `maxUnavailable: 0`                                                                           | Accepted, although it can block a drain                                    |
| `sleep: 180`, from the official tutorial                                                                      | Refused: `cannot unmarshal number`                                         |
| A sleep longer than the grace period                                                                          | Refused: `must be non-negative and less than`                              |
| A sleep equal to the grace period                                                                             | Accepted, although the message above says "less than"                      |
| `maxUnavailable: 0` with `maxSurge: 0`                                                                        | Refused: ``may not be 0 when `maxSurge` is 0``                             |
| A budget with both `minAvailable` and `maxUnavailable`                                                        | Refused: `cannot be both set`                                              |
| `minReadySeconds: 600` with the default progress deadline                                                     | Refused: `must be greater than minReadySeconds`                            |
| A selector that doesn't match the Pod's labels                                                                | Refused: `` `selector` does not match template `labels` ``                 |
| A startup probe on an init container that isn't a sidecar                                                     | Refused: `may not be set for init containers without restartPolicy=Always` |
| `podFailurePolicy` with `restartPolicy: OnFailure`                                                            | Refused: `only "Never" is supported`                                       |
| `TZ=UTC` inside `schedule`                                                                                    | Refused: `use timeZone field instead`                                      |

**Real requests to the same API servers.** These created objects, and set each Pod's and budget's status by hand, because no controller or kubelet ran in this test:

- **A changed selector:** refused with `field is immutable`. A second Deployment with the same selector was accepted.
- **An eviction with no room in the budget:** refused with 429. With room for one, it was allowed.
- **An eviction of an unready Pod with the budget unmet:** refused with 429 under `IfHealthyBudget`, and allowed under `AlwaysAllow`.
- **An eviction of a Pod that two budgets match:** refused with 500, although each budget allowed one.

**The real scheduler and CronJob controller, on 2026-12-30.** These were the release binaries for 1.35.12, 1.36.8, 1.37.4, and 1.38.0, each run against its own API server. The nodes were objects with no kubelet, one of them much larger, so that the scheduler has a reason to put both Pods there. Each case placed two replicas, six times, and all four versions gave the same results:

| Nodes                        | No entries, so the defaults                | The node entry                                   | Both entries                                |
| ---------------------------- | ------------------------------------------ | ------------------------------------------------ | ------------------------------------------- |
| No zone labels               | Separate nodes                             | Separate nodes                                   | **Same node, six times of six**             |
| All labelled, in three zones | Separate nodes and zones                   | Separate nodes, and the same zone in four of six | Separate nodes and zones                    |
| Two of four labelled         | Separate nodes, both unlabelled every time | Separate nodes, one labelled and one not         | Separate nodes, and never an unlabelled one |

For the CronJob controller, three CronJobs ran every minute, with a last run set to three hours before. One had no `startingDeadlineSeconds`, one had 200, and one had 10800, whose window holds 180 schedules. Every version started one Job for each, for the most recent schedule. The first and the third also got the `TooManyMissedTimes` warning.

**A failed rollout, on 2026-12-30.** The real Deployment, ReplicaSet, and disruption controllers ran at the same four versions, with the default rollout settings and the recommended budget. The test marked the first Pods ready by hand, changed the image, and left the new Pods unready until the progress deadline. It then sent a dry-run eviction for an old Pod and a new one. Every version gave the same results, and allowed the eviction of a new, unready Pod each time:

| Replicas | Old Pods left, all available | New Pods, all unready | Evicting an old Pod |
| -------- | ---------------------------- | --------------------- | ------------------- |
| 1        | 1                            | 1                     | Allowed             |
| 2        | 2                            | 1                     | Allowed             |
| 3        | 3                            | 1                     | Allowed             |
| 4        | 3                            | 2                     | Refused with 429    |
| 8        | 6                            | 4                     | Refused with 429    |
| 10       | 8                            | 5                     | Refused with 429    |

**A budget with `maxUnavailable: 0`, on 2026-12-30.** The same controllers ran a rollout at 2 and 3 replicas, with `AlwaysAllow`. Every version refused to evict a healthy old Pod while the new Pod was unready, and allowed it once the extra Pod was healthy. It always allowed the eviction of the unready Pod.

**Untested, because the machine has no container runtime.** Nothing here ran a container, so these claims rest on their sources. Each needs a kind cluster:

| Claim                                                               | What would test it                                                                                        |
| ------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| The sleep prevents failed requests, and how long it has to be       | Send steady traffic through a rollout, with several sleep lengths, and count the errors                   |
| What a hook that uses the whole grace period leaves the app         | Log the time of SIGTERM in a container whose sleep equals its grace period                                |
| The hook delays a restart after a liveness failure                  | Fail a liveness probe, and compare the restart time with and without the hook                             |
| `kubectl drain` waits for a stalled rollout with 4 or more replicas | Stall a rollout on a cluster of several nodes, drain a node that runs an old Pod, then revert the rollout |
| The sidecar's start and stop order                                  | Log both containers' start and stop times, with and without the startup probe                             |

**Advisories, checked 2026-12-30.** The topic recommends no tool besides Kubernetes and `kubectl`. The [official CVE feed](https://kubernetes.io/docs/reference/issues-security/official-cve-feed/) marks its latest three for Kubernetes itself as fixed:

- [CVE-2026-126533](https://github.com/kubernetes/kubernetes/issues/144790) and [CVE-2026-124275](https://github.com/kubernetes/kubernetes/issues/144789) affect versions up to 1.35.11, 1.36.7, and 1.37.3. Neither lists 1.38.0.
- [CVE-2026-2270](https://github.com/kubernetes/kubernetes/issues/142097) is in the StatefulSet controller. It's fixed in 1.35.9, 1.36.5, and 1.37.1.

The GitHub Advisory Database lists none for `k8s.io/kubectl`, or for kube-linter, which the next section names.

## What this means for the repository

**Promote it, in part.** No opinion covers workloads, so `resolve-research` should create `opinions/workloads.md`, and change the Deployment template with it. The [settled decisions](#settled-decisions) say what goes in. Leave out each claim marked **unsupported**.

### Changes to `templates/deployment/web.yaml`

| Addition                                                          | Suits                                                                     |
| ----------------------------------------------------------------- | ------------------------------------------------------------------------- |
| `readinessProbe`                                                  | Every app that serves traffic. The path is a sample value                 |
| `preStop` sleep, with 15 seconds as a sample value to measure     | Every app that serves traffic. A queue worker doesn't need it             |
| A PodDisruptionBudget                                             | Every app with more than one replica                                      |
| `startupProbe`, `livenessProbe`, `minReadySeconds`, and a sidecar | Some apps, so describe them in the opinion and leave them out of the file |

Don't add a `strategy` block. Don't add `topologySpreadConstraints` either, but add a comment that gives three facts. When no node has a zone label, use the node entry. When only some have one, link the [`kubernetes-docs` section](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/#internal-default-constraints) and say no more. An entry replaces any default constraints that the operator set, so ask before adding one. Without entries, the template keeps the scheduler's defaults, which it has today. The template has 2 replicas already, and the selector it needs. Three details for the change:

- **The probe works with the template's NetworkPolicy.** Traffic between a Pod and its own node is always allowed ([Kubernetes: Network Policies](https://kubernetes.io/docs/concepts/services-networking/network-policies/)). Untested here, and `just run-templates` would show it.
- **`cmd/kube-linter/config.yaml` excludes `no-anti-affinity` until this opinion exists.** Keep the exclusion and change its reason, because kube-linter 0.8.3 accepts only `podAntiAffinity`, and the opinion relies on the scheduler's defaults. The new budget passes its default checks, and `maxUnavailable: 0` in a budget fails `pdb-max-unavailable`.
- **`just run-templates` swaps in agnhost 2.67.0, which serves `/readyz`.** A probe on that path needs no change there. The endpoint is in the [source at the commit that set version 2.67.0](https://github.com/kubernetes/kubernetes/blob/5fd1d0ba16b6f9e04f68e09312f50807db812fcb/test/images/agnhost/netexec/netexec.go#L224). The path is also in the binary inside the image that the recipe pins by digest, for `amd64`. The image wasn't run.

### Settled decisions

The maintainer settled these on 2026-12-30:

1. **A readiness probe can check a shared dependency, but only one that every request needs.** The citable sources support that much. The case against any check rests on `colin-breck` and Henning Jacobs, so it stays out of the opinion.
2. **No liveness probe, unless a restart fixes a known hang.** `kubernetes-docs` supports it. Name the other view, which `kostis-kapelonis` and the `learnkube` checklist hold.
3. **A `preStop` sleep goes in, and its length is a sample value.** The support is for why the delay is needed. Present 15 seconds as an example from `learnkube` to measure, never as a rule.
4. **The disruption budget goes in the template.** An app that drops to one replica can still be drained, because `maxUnavailable: 1` allows it. The opinion has to say that a Deployment's stalled rollout with 4 or more replicas uses up the budget, and can block a drain.
5. **For Jobs, the only recommendation is that the work can run twice.** Describe the other fields as facts, and give no default for `concurrencyPolicy`.
6. **`learnkube` is citable for how something works, after a check against `kubernetes-docs`.** Its [production checklist](https://learnkube.com/production-best-practices) can also support a recommendation that another unmarked citable source makes, but never alone, as its [source note](../AWESOME-HUMANS.md#learnkube-citable) says. `kubernetes-docs` and `kubernetes-blog` count as one other source.
7. **Spreading depends on the zone label.** When every node has one, rely on the scheduler's defaults. When none has, add the node entry. When only some have, the opinion and the template's comment link the [`kubernetes-docs` section](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/#internal-default-constraints) and say no more, because no citable source picks an entry. An entry replaces any default constraints that the operator set, so ask before adding one. The template has no entries.

One result follows from the sixth decision: **`maxUnavailable: 0` stays out** of the opinion and the template, because it has no second source.

### Sources to vet

- **`colin-breck`, on the watch list:** A promotion would add a citable argument against failing readiness on a shared dependency, with a worked example of every Pod going unready at once. It would also support a timeout longer than the dependency's slowest response. Dormancy still blocks it, and only a new Kubernetes post would clear that.
- **Henning Jacobs, unvetted:** The 2019 post is the plainest case for leaving liveness out, and began as internal documentation for developers at Zalando. Check for recent writing on Kubernetes first, because dormancy could block it too.

**Nothing published in this repository is stale.** Two mistakes are worth reporting to `kubernetes/website`: `sleep: 180` in the tutorial, and the 100 missed schedules in the 1.35 and 1.36 pages.
