---
targets: [kubernetes-1.38]
last-reviewed: 2026-12-30
sources:
  [denis-germain, kostis-kapelonis, kubernetes-blog, kubernetes-docs, learnkube]
---

# Workloads

**Question:** How should somebody deploying an app run it so that it stays up through rollouts, node drains, and its own failures?

This topic is for people deploying apps. Run at least two replicas in a [Deployment](https://kubernetes.io/docs/reference/kubernetes-api/apps/deployment-v1/). Give each container a readiness probe, handle SIGTERM, and delay it with a 15-second `preStop` sleep. Keep full capacity during a rollout, and set a disruption budget that always leaves room for a drain. Prefer separate nodes and zones, and add a liveness probe only for a hang that a restart fixes.

Every field recommended here is stable in Kubernetes 1.35 to 1.38. [Feature stages](#feature-stages) has the detail, and [What was checked](#what-was-checked) says which claims are untested.

These subjects belong to other topics:

- **Resources:** requests, limits, and autoscaling, including who sets `replicas` when an autoscaler does.
- **Networking:** Services, Gateway API, and NetworkPolicy.
- **Configuration:** Kustomize and Helm.
- **[Security](../opinions/security.md):** the security context, service accounts, Secrets, and images.

## Recommendations in order of importance

`kubernetes-docs`, `kubernetes-blog`, `learnkube`, `kostis-kapelonis`, and `denis-germain` are all citable. `kubernetes-docs` and `kubernetes-blog` come from the same project, so they count as one voice below.

| Rank | Recommendation                                                     | Support                                                                 | Suits     |
| ---- | ------------------------------------------------------------------ | ----------------------------------------------------------------------- | --------- |
| 1    | A readiness probe on every container that serves traffic           | `kubernetes-docs`, `learnkube`, `kostis-kapelonis`                      | Most apps |
| 2    | Handle SIGTERM, with a 15-second `preStop` sleep before it         | `learnkube` for the sleep, `kubernetes-docs` for how                    | Most apps |
| 3    | At least two replicas, spread by preference                        | `kubernetes-docs`, `learnkube`                                          | Most apps |
| 4    | A budget with `maxUnavailable: 1` and `AlwaysAllow`                | `kubernetes-docs`, and `learnkube` for having a budget                  | Most apps |
| 5    | `maxUnavailable: 0` in the rollout, and a pipeline that waits      | `learnkube`, `kubernetes-docs` for how                                  | Most apps |
| 6    | No liveness probe unless a restart fixes a known hang              | `kubernetes-docs`, against `kostis-kapelonis`                           | Every app |
| 7    | A Deployment, unless the app needs identity or finishes            | `kubernetes-docs`                                                       | Every app |
| 8    | A native sidecar with a startup probe for a helper the app needs   | `denis-germain`, `kubernetes-docs`, `kubernetes-blog`                   | Some apps |
| 9    | Idempotent work for scheduled Jobs, then deadlines and a time zone | `kubernetes-docs` for idempotent work. The settings are **unsupported** | Some apps |
| 10   | A small selector that never changes                                | `kubernetes-docs`                                                       | Every app |

## The manifest

This Deployment and budget hold ranks 1 to 5, for an app that serves requests. The manifest leaves out `resources`, because the Resources topic covers them.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  labels:
    app.kubernetes.io/name: web
spec:
  replicas: 2 # Sample value: at least 2
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 0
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
      topologySpreadConstraints:
        - maxSkew: 1
          topologyKey: kubernetes.io/hostname
          whenUnsatisfiable: ScheduleAnyway
          labelSelector:
            matchLabels:
              app.kubernetes.io/name: web
        - maxSkew: 1
          topologyKey: topology.kubernetes.io/zone
          whenUnsatisfiable: ScheduleAnyway
          labelSelector:
            matchLabels:
              app.kubernetes.io/name: web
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
                seconds: 15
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

When an app does need one, set a higher `failureThreshold` than the readiness probe has, so that the Pod stops getting traffic before it restarts. This fragment of a container, with a [startup probe](#startup) for a slow start, passed the dry run inside the manifest above:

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

- **Whether every app needs one:** `kostis-kapelonis` says that all applications should have health probes, and LearnKube's checklist item names all three. `kubernetes-docs` makes liveness optional. Henning Jacobs, who is unvetted, says to avoid it without a clear use case.
- **Whether both probes can share an endpoint:** `kostis-kapelonis` lists sharing one as a pitfall. `kubernetes-docs` calls "the same low-cost HTTP endpoint", with a higher `failureThreshold`, a common pattern. Separate endpoints satisfy both, and are the only choice once readiness checks a dependency.

### Startup

**Add a [`startupProbe`](https://kubernetes.io/docs/reference/kubernetes-api/core/pod-v1/) when the app has a liveness probe and starts slowly.** The other probes wait until it succeeds. `kubernetes-docs` says to use one when startup takes longer than `initialDelaySeconds + failureThreshold × periodSeconds`, which is 30 seconds with the defaults ([Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/#when-should-you-use-a-startup-probe)).

An app with only a readiness probe doesn't need one, because an unready container isn't restarted. A startup probe that fails does restart the container, so a limit set too low creates a crash loop.

## Graceful shutdown

**Handle SIGTERM in the app.** Finish the requests in progress, close connections, and exit before the grace period ends. The signal goes to process 1, so start the app with the exec form of `CMD` or `ENTRYPOINT`, or end a wrapper script with `exec` ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices)).

**Add a [`preStop`](https://kubernetes.io/docs/concepts/containers/container-lifecycle-hooks/) sleep of 15 seconds.** Two things start together when a Pod is deleted. The kubelet begins to stop the container, and "at the same time" the control plane updates the Pod's endpoints ([Kubernetes: Termination of Pods](https://kubernetes.io/docs/concepts/workloads/pods/pod-termination/#pod-termination-flow)). Nothing waits for each proxy to catch up, so a Pod that exits at once can still be sent requests ([LearnKube: Graceful shutdown in Kubernetes](https://learnkube.com/graceful-shutdown), 2024-04). The sleep keeps the app serving until the proxies have stopped using it.

- **Use the built-in `sleep` action,** which needs no `sleep` binary in the image ([Kubernetes Enhancement Proposal 3960: Pod lifecycle sleep action](https://www.kubernetes.dev/resources/keps/3960/)). An `exec` hook fails in the image without a shell that [opinions/security.md](../opinions/security.md) recommends.
- **Count the sleep in `terminationGracePeriodSeconds`.** The countdown starts before the hook, so the default of 30 seconds leaves 15 for the app. Raise it when the slowest request takes longer.
- **Keep the total short.** `learnkube` says to keep the wait within 30 seconds, because Pods that are slow to stop pile up during a rollout. For work that takes hours, it recommends a new Deployment for each release instead of a long grace period.
- **The sleep doesn't replace the signal handler.** `learnkube` says so directly in its checklist.

**The length has one citable source.** `learnkube` uses 15 seconds, and says to raise it if a component takes longer. `kubernetes-docs` gives no number. [Gruntwork](https://www.gruntwork.io/blog/delaying-shutdown-to-wait-for-pod-deletion-propagation), which is unvetted, uses 5 seconds, and quotes a recommendation of 5 to 10. The right value depends on the cluster's proxies and load balancers, so measure it under load.

Two mistakes to check for:

- **A hook as long as the grace period.** The API server refuses a sleep of 45 seconds with a 30-second grace period, but accepts a sleep of 30. The app then has almost no time after SIGTERM: `kubernetes-docs` describes a one-off extension of 2 seconds. `learnkube` says that SIGTERM is never sent in this case. Follow `kubernetes-docs`, and leave time to spare.
- **The example in the official tutorial.** [Explore Termination Behavior for Pods And Their Endpoints](https://kubernetes.io/docs/tutorials/services/pods-and-endpoint-termination-flow/) writes `sleep: 180`, and every supported version refuses it. The field is `sleep.seconds`.

The kubelet also runs the hook when a liveness or startup probe fails ([Kubernetes: Container Lifecycle Hooks](https://kubernetes.io/docs/concepts/containers/container-lifecycle-hooks/#container-hooks)). A 15-second sleep therefore delays that restart by up to 15 seconds.

## Rollouts

**Set `maxUnavailable: 0` under [`strategy.rollingUpdate`](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#rolling-update-deployment), and leave `maxSurge` at its default of 25%.** Kubernetes then adds a Pod before it removes one. The default `maxUnavailable` is 25%, rounded down, so it's 0 for up to three replicas and 1 from the fourth. Setting it keeps the behaviour the same as the app scales. The cost is spare room in the cluster for the extra Pods.

`learnkube` says that production manifests should set the rollout fields explicitly, and shows `maxUnavailable: 0` with `maxSurge: 1` ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices)). `kubernetes-blog` warns against "setting default values that are already handled by Kubernetes" ([Kubernetes Blog: Kubernetes Configuration Good Practices](https://kubernetes.io/blog/2025/11/25/configuration-good-practices/), 2025-11-25). Setting only the value that differs from the default follows both.

**Set `minReadySeconds` when a Pod can pass its probe and then crash.** The Deployment counts a new Pod as available only once it's been ready for that long. It slows the rollout, and doesn't delay traffic to the Pod ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices)). No source gives a value for a Deployment, so the manifest leaves it out.

**Make the pipeline run `kubectl rollout status`, and fail when it does.** A failed rollout doesn't roll back. After [`progressDeadlineSeconds`](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#progress-deadline-seconds), 600 by default, the Deployment gets the reason `ProgressDeadlineExceeded`, and "Kubernetes takes no action on a stalled Deployment other than to report a status condition" ([Kubernetes: Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#failed-deployment)). With `maxUnavailable: 0`, the old Pods keep serving. `kubectl rollout status` exits with a non-zero code at the deadline ([LearnKube: How to Rollback a Deployment in Kubernetes](https://learnkube.com/kubernetes-rollbacks), 2026-02-23).

**Use `type: Recreate` when two versions can't run at once.** It stops every old Pod first, so it causes downtime. A rolling update always runs both versions for a while, so each release has to work beside the one before it ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices)).

**Leave `revisionHistoryLimit` at its default of 10.** LearnKube contradicts itself here. Its rollback article sets the field to 0, so that nobody runs `kubectl rollout undo` and drifts from Git. Its newer checklist offers the same command as a quick way back. `kubernetes-docs` warns that with 0, "a new Deployment rollout cannot be undone".

## Replicas, budgets, and spreading

### Replicas

**Run at least two replicas of anything that has to stay up.** The default is one, and then every drain is an outage. Run three when one Pod can't take the whole load, because a drain or a node failure leaves two replicas with one. `kubernetes-docs` says to replicate for availability ([Kubernetes: Disruptions](https://kubernetes.io/docs/concepts/workloads/pods/disruptions/#dealing-with-disruptions)), and `learnkube` lists "More than one replica is running" as a check. The rule for three is arithmetic, and no source states it, so it's **unsupported**.

### Disruption budgets

**Give each app with two or more replicas a [PodDisruptionBudget](https://kubernetes.io/docs/reference/kubernetes-api/policy/pod-disruption-budget-v1/) with `maxUnavailable: 1` and `unhealthyPodEvictionPolicy: AlwaysAllow`.**

- **`maxUnavailable`, not `minAvailable`:** `kubernetes-docs` recommends it because it "automatically responds to changes in the number of replicas" ([Kubernetes: Specifying a Disruption Budget for your Application](https://kubernetes.io/docs/tasks/run-application/configure-pdb/#specifying-a-poddisruptionbudget)). `learnkube` says that it "can be easier to understand".
- **`AlwaysAllow`:** By default, a drain waits for an app whose Pods are crashing to become healthy. `kubernetes-docs` recommends `AlwaysAllow` ([Kubernetes: Disruptions](https://kubernetes.io/docs/concepts/workloads/pods/disruptions/#pod-disruption-budgets)). `kubernetes-blog` thinks it "will often be a better choice", but not for a critical workload whose unhealthy Pods still guard data ([Kubernetes Blog: Kubernetes 1.26: Eviction policy for unhealthy pods guarded by PodDisruptionBudgets](https://kubernetes.io/blog/2023/01/06/unhealthy-pod-eviction-policy-for-pdbs/), 2023-01-06).

**These settings block a drain.** The API server accepts all of them:

| Setting                                              | What happens                                                            |
| ---------------------------------------------------- | ----------------------------------------------------------------------- |
| `maxUnavailable: 0`, or `0%`                         | No Pod can be evicted, so the drain never completes                     |
| `minAvailable` equal to the replica count, or `100%` | The same. `minAvailable: 1` with one replica is the common case         |
| Two budgets that match one Pod                       | Every eviction fails with a 500 error, even when both budgets have room |
| `IfHealthyBudget`, the default, with crashing Pods   | Evictions fail with a 429 error until enough Pods are healthy           |

The first two rows come from `kubernetes-docs` ([Kubernetes: Specifying a Disruption Budget for your Application](https://kubernetes.io/docs/tasks/run-application/configure-pdb/#specifying-a-poddisruptionbudget)). The last two were also tested, as [What was checked](#what-was-checked) describes.

**A budget covers evictions only.** It doesn't limit a rollout, a scale-down, a deleted Pod, or a node that crashes. For one replica, skip the budget and accept a short outage, which is the first solution that `kubernetes-docs` gives.

### Spreading

**Add a [`topologySpreadConstraints`](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/) entry for nodes and one for zones, each with `maxSkew: 1` and `whenUnsatisfiable: ScheduleAnyway`.** Without any, the scheduler already prefers to spread, but with a skew of 3 across nodes and 5 across zones. Two replicas on one node are within that ([Kubernetes: Pod Topology Spread Constraints](https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/#internal-default-constraints)).

`learnkube` recommends the zone entry with these values, and says to spread across nodes too ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices)). `kubernetes-docs` gives the reason for the node entry: with two Pods on one node, "a single node failure takes your workload offline".

- **`ScheduleAnyway` is a preference.** Two replicas can still share a node. `DoNotSchedule` guarantees the spread, but leaves a Pod pending when a zone is full, which can stall a rollout or a drain.
- **Match `labelSelector` to the Pod's own labels.** The API server accepts a selector that matches nothing, and the constraint then does nothing useful.
- **Rollouts skew the spread.** The scheduler counts the old version's Pods too. `matchLabelKeys` fixes that, but it's beta, as [Coming next](#coming-next) describes.

## Init containers and sidecars

**Use an init container for setup that has to finish before the app starts, and make it safe to run twice.** Kubernetes can run it again, so its code "should be idempotent" ([Kubernetes: Init Containers](https://kubernetes.io/docs/concepts/workloads/pods/init-containers/#detailed-behavior)). A regular init container can't have probes or a `preStop` hook.

**Run a database migration as a Job, not an init container.** An init container runs once for each Pod, so several replicas run the migration at the same time. `kubernetes-blog` holds both views: one post gives migration as a use for a Job ([Kubernetes Blog: Kubernetes Configuration Good Practices](https://kubernetes.io/blog/2025/11/25/configuration-good-practices/)), and another lists it for an init container ([Kubernetes Blog: Kubernetes Multicontainer Pods: An Overview](https://kubernetes.io/blog/2025/04/22/multi-container-pods-overview/), 2025-04-22). The reason given here is this topic's own reading, so the choice is **unsupported**.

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

These settings matter most:

| Field                                           | Default                     | Set it because                                                                   |
| ----------------------------------------------- | --------------------------- | -------------------------------------------------------------------------------- |
| `activeDeadlineSeconds`, on the Job             | No limit                    | A Job that hangs otherwise runs until someone deletes it                         |
| `backoffLimit`                                  | 6                           | Each retry repeats the work                                                      |
| `podFailurePolicy`, ignoring `DisruptionTarget` | None                        | A drained node otherwise uses up a retry                                         |
| `ttlSecondsAfterFinished`                       | Never cleaned up            | A Job with no CronJob stays in the cluster. A CronJob has history limits instead |
| `timeZone`                                      | The controller's local zone | The schedule otherwise depends on how the control plane is set up                |
| `concurrencyPolicy`                             | `Allow`                     | A slow run otherwise overlaps the next                                           |
| `startingDeadlineSeconds`                       | No deadline                 | It limits how late a run can start, and avoids the 1.35 and 1.36 behaviour below |

**On 1.35 and 1.36, a CronJob with no `startingDeadlineSeconds` can stop running.** After more than 100 missed schedules, the controller "does not start the Job and logs the error" ([Kubernetes 1.36: CronJob](https://v1-36.docs.kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/#job-creation)). From 1.37, it records a warning and starts the most recent one ([Kubernetes 1.37: CronJob](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/#job-creation)). Don't set the field below 10 seconds, because the controller checks only that often.

`kubernetes-docs` describes each field, and recommends only `ttlSecondsAfterFinished`. Setting the others together, and `Forbid` in particular, is this topic's own judgement, so it's **unsupported**. This CronJob applies them, with a sidecar that has a startup probe. It leaves out `resources` too:

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: report
spec:
  schedule: "0 3 * * *" # Sample value
  timeZone: Etc/UTC
  concurrencyPolicy: Forbid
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

**Never let two workloads share a selector.** "Kubernetes doesn't stop you from overlapping", and the controllers can then conflict ([Kubernetes: Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#creating-a-deployment)). Use the same selector in the budget and the spread constraints.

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

- **`matchLabelKeys: [pod-template-hash]`** makes a spread constraint count only the new version's Pods. It's beta in every supported version, and a cluster can turn it off. The manifest above passed the dry run on all four versions with it added.
- **The EvictionRequest API** lets an app start a replacement before a drained Pod stops. It's alpha in 1.38, behind the `EvictionRequestAPI` feature gate, and `kubectl drain` doesn't use it ([Kubernetes: Safely Drain a Node](https://kubernetes.io/docs/tasks/administer-cluster/safely-drain-node/#evictionrequest-api)).

## What was checked

**The dry run, on 2026-12-30.** It used the approach of `just dry-run-templates`: an API server for each version, started for the test and stopped after it. The versions were 1.35.0, 1.36.2, 1.37.0, and 1.38.0, and all four gave the same results.

| Manifest                                                                      | Result on all four versions                                                |
| ----------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| The Deployment and budget, and the CronJob                                    | Accepted, with no warning                                                  |
| The Deployment with the liveness and startup probes, or with `matchLabelKeys` | Accepted, with no warning                                                  |
| The budget with `maxUnavailable: 0`                                           | Accepted, although it blocks every drain                                   |
| `sleep: 180`, from the official tutorial                                      | Refused: `cannot unmarshal number`                                         |
| A sleep longer than the grace period                                          | Refused: `must be non-negative and less than`                              |
| A sleep equal to the grace period                                             | Accepted, although the message above says "less than"                      |
| `maxUnavailable: 0` with `maxSurge: 0`                                        | Refused: ``may not be 0 when `maxSurge` is 0``                             |
| A budget with both `minAvailable` and `maxUnavailable`                        | Refused: `cannot be both set`                                              |
| `minReadySeconds: 600` with the default progress deadline                     | Refused: `must be greater than minReadySeconds`                            |
| A selector that doesn't match the Pod's labels                                | Refused: `` `selector` does not match template `labels` ``                 |
| A startup probe on an init container that isn't a sidecar                     | Refused: `may not be set for init containers without restartPolicy=Always` |
| `podFailurePolicy` with `restartPolicy: OnFailure`                            | Refused: `only "Never" is supported`                                       |
| `TZ=UTC` inside `schedule`                                                    | Refused: `use timeZone field instead`                                      |

**Real requests to the same API servers.** These created objects, and set each Pod's and budget's status by hand, because no controller or kubelet runs:

- **A changed selector:** refused with `field is immutable`. A second Deployment with the same selector was accepted.
- **An eviction with no room in the budget:** refused with 429. With room for one, it was allowed.
- **An eviction of an unready Pod with the budget unmet:** refused with 429 under `IfHealthyBudget`, and allowed under `AlwaysAllow`.
- **An eviction of a Pod that two budgets match:** refused with 500, although each budget allowed one.

**Untested, because the machine has no container runtime.** An API server runs no Pods, so these claims rest on their sources. Each needs a kind cluster:

| Claim                                                       | What would test it                                                                      |
| ----------------------------------------------------------- | --------------------------------------------------------------------------------------- |
| The sleep prevents failed requests                          | Send steady traffic through a rollout, with and without the sleep, and count the errors |
| What a hook that uses the whole grace period leaves the app | Log the time of SIGTERM in a container whose sleep equals its grace period              |
| The hook delays a restart after a liveness failure          | Fail a liveness probe, and compare the restart time with and without the hook           |
| `maxUnavailable: 0` keeps the old Pods when a rollout fails | Roll out an image that never becomes ready, and watch the old Pods and the exit code    |
| `ScheduleAnyway` separates two replicas                     | Schedule them on a cluster of several nodes with zone labels, then roll out twice       |
| The sidecar's start and stop order                          | Log both containers' start and stop times, with and without the startup probe           |
| A CronJob stops after 100 missed schedules on 1.35 and 1.36 | Stop the controller manager for over 100 schedules on 1.36 and 1.37                     |

**Advisories, checked 2026-12-30.** The topic recommends no tool besides Kubernetes and `kubectl`. The [official CVE feed](https://kubernetes.io/docs/reference/issues-security/official-cve-feed/) marks its latest three for Kubernetes itself as fixed:

- [CVE-2026-126533](https://github.com/kubernetes/kubernetes/issues/144790) and [CVE-2026-124275](https://github.com/kubernetes/kubernetes/issues/144789) affect versions up to 1.35.11, 1.36.7, and 1.37.3. Neither lists 1.38.0.
- [CVE-2026-2270](https://github.com/kubernetes/kubernetes/issues/142097) is in the StatefulSet controller. It's fixed in 1.35.9, 1.36.5, and 1.37.1.

The GitHub Advisory Database lists none for `k8s.io/kubectl`, or for kube-linter, which the next section names.

## What this means for the repository

**Promote it, in part.** No opinion covers workloads, so `resolve-research` should create `opinions/workloads.md`, and change the Deployment template with it. Leave out each claim marked **unsupported** unless a decision below settles it.

### Changes to `templates/deployment/web.yaml`

| Addition                                                          | Suits                                                                     |
| ----------------------------------------------------------------- | ------------------------------------------------------------------------- |
| `readinessProbe`                                                  | Every app that serves traffic. The path is a sample value                 |
| `preStop` sleep of 15 seconds                                     | Every app that serves traffic. A queue worker doesn't need it             |
| `maxUnavailable: 0`                                               | Every app that can run two versions at once                               |
| Two `topologySpreadConstraints` entries                           | Every app with more than one replica                                      |
| A PodDisruptionBudget                                             | Every app with more than one replica                                      |
| `startupProbe`, `livenessProbe`, `minReadySeconds`, and a sidecar | Some apps, so describe them in the opinion and leave them out of the file |

The template has 2 replicas already, and the selector it needs. Three details for the change:

- **The probe works with the template's NetworkPolicy.** Traffic between a Pod and its own node is always allowed ([Kubernetes: Network Policies](https://kubernetes.io/docs/concepts/services-networking/network-policies/)). Untested here, and `just run-templates` would show it.
- **`cmd/kube-linter/config.yaml` excludes `no-anti-affinity` until this opinion exists.** Keep the exclusion and change its reason, because kube-linter 0.8.3 accepts only `podAntiAffinity`, not a spread constraint. The new budget passes its default checks, and `maxUnavailable: 0` in a budget fails `pdb-max-unavailable`.
- **`just run-templates` swaps in agnhost,** which serves `/readyz` and `/healthz`, so a probe on `/readyz` needs no change there ([kubernetes/kubernetes: `netexec.go` at v1.38.0](https://github.com/kubernetes/kubernetes/blob/v1.38.0/test/images/agnhost/netexec/netexec.go)).

### Decisions for the maintainer

1. **Can a readiness probe check a shared dependency?** Pick yes, but only one that every request needs. The citable sources support that much. The case against rests on `colin-breck` and Henning Jacobs.
2. **Is a liveness probe off by default?** Pick yes. `kubernetes-docs` supports it, against `kostis-kapelonis`.
3. **Is 15 seconds the default sleep?** Pick yes, and name `learnkube` as its one source.
4. **Does the budget go in the template?** Pick yes. An app that drops to one replica can still be drained, because `maxUnavailable: 1` allows it.
5. **Do the Job settings become an opinion?** Pick the idempotence rule, `timeZone`, and `startingDeadlineSeconds` as facts about each field. Hold `Forbid` as a default until a source supports it.

### Sources to vet

- **`colin-breck`, on the watch list:** A promotion would add a citable argument against failing readiness on a shared dependency, with a worked example of every Pod going unready at once. It would also support a timeout longer than the dependency's slowest response. Dormancy still blocks it, and only a new Kubernetes post would clear that.
- **Henning Jacobs, unvetted:** The 2019 post is the plainest case for leaving liveness out, and began as internal documentation for developers at Zalando. Check for recent writing on Kubernetes first, because dormancy could block it too.

**Nothing published is stale.** The mistake in the official tutorial is worth reporting to `kubernetes/website`.
