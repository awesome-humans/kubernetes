---
targets: [kubernetes-1.38]
last-reviewed: 2026-12-30
sources:
  [denis-germain, kostis-kapelonis, kubernetes-blog, kubernetes-docs, learnkube]
---

# Resources for people deploying apps

**Question:** How should somebody deploying an app set its CPU and memory, and scale it? Answer for the current stable minor version and every supported one. The reader writes the app's manifests, and doesn't run the cluster.

**Recommendation:** Give every container a CPU request and a memory request that you measured under load. Set the memory limit equal to the memory request, and leave out the CPU limit, except in [two cases](#when-to-set-one). Tell the language runtime about both numbers. If replicas share the load, scale with a HorizontalPodAutoscaler (HPA), and remove `spec.replicas` from the manifest. All of this is stable on 1.35 to 1.38, the versions that [Kubernetes: Releases](https://kubernetes.io/releases/) supports on 2026-12-30.

In order of importance:

1. [Set CPU and memory requests](#requests) on every container, from measurements. Scheduling, eviction, and autoscaling all read them.
2. [Set `limits.memory` equal to `requests.memory`](#memory-limit), above the highest use you measured.
3. [Leave out `limits.cpu`](#cpu-limit), except in the two cases listed there.
4. [Pass the numbers to the runtime](#language-runtimes), because some runtimes read only the limits, and some read neither.
5. [Scale horizontally on a metric that follows the load](#horizontal-autoscaling), and let the HPA own the replica count.
6. [Use the Vertical Pod Autoscaler (VPA) for recommendations](#vertical-autoscaling-and-resizing) where the cluster has it. This one is unsupported.

[Limits on ephemeral storage](#ephemeral-storage) wait for a second source, so they aren't in the list.

No source ranks these, so the order is a judgement that rests on this topic's own reading. Items 1 and 2 matter most, because getting them wrong can stop the app. A wrong value in item 3 slows it down.

**What was tested:** each result marked "tested" comes from real API servers for 1.35.0, 1.36.2, 1.37.0, and 1.38.0, on 2026-12-30. An API server runs no Pods, so anything a scheduler, a kubelet, a kernel, or an autoscaler does is "untested". [Dry-run results](#dry-run-results) has the details.

**How this topic uses `learnkube`.** [The roster note](../AWESOME-HUMANS.md#learnkube-citable) sets this rule, as of 2026-12-30:

- It's citable for how something works, after a check against `kubernetes-docs`.
- Its [production readiness checklist](https://learnkube.com/production-best-practices) can also support a recommendation that another unmarked citable source makes, but never alone. This topic counts `kubernetes-docs` and `kubernetes-blog` as one other source, which is its own reading, and stricter than the note. None of the sources cited here is marked.
- Its article on setting requests and limits is now part of a sponsored guide, so this topic doesn't cite it.

## Requests

**Set `requests.cpu` and `requests.memory` on every container, including init containers and sidecars.** A request does four jobs:

| Job                | What Kubernetes does with the request                                                                                                                                                                                                                                                     |
| ------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Scheduling         | Places the Pod only where the sum of requests fits the node, even when actual use is low ([Kubernetes: Resource Management for Pods and Containers](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/#how-pods-with-resource-requests-are-scheduled))        |
| CPU contention     | Uses the CPU request as a weight, so a larger request gets more CPU time on a busy node ([Kubernetes: Resource Management for Pods and Containers](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/#how-pods-with-resource-limits-are-run))                 |
| Memory pressure    | Evicts Pods that use more than their request first ([Kubernetes: Node-pressure Eviction](https://kubernetes.io/docs/concepts/scheduling-eviction/node-pressure-eviction/#pod-selection-for-kubelet-eviction))                                                                             |
| Horizontal scaling | Divides use by the request to get utilisation, and takes no action on that metric when a container has no request ([Kubernetes: Horizontal Pod Autoscaling](https://kubernetes.io/docs/concepts/workloads/autoscaling/horizontal-pod-autoscale/#how-does-a-horizontalpodautoscaler-work)) |

All four rows are `kubernetes-docs`, and all four are untested here.

Two citable sources recommend it. `kubernetes-docs` says that "it's important to set Pod resource requests correctly" when nodes scale automatically ([Kubernetes: Node Autoscaling](https://kubernetes.io/docs/concepts/cluster-administration/node-autoscaling/#vertical-workload-autoscaling)). `learnkube`'s checklist says that "every container should have CPU and memory requests, as well as a memory limit".

**Choose the numbers from measurements under representative load, and look at the range, not the average.** `kostis-kapelonis` says that "simply looking at the average memory and CPU usage of an application is not enough", and to examine it "under extreme conditions" ([Kostis Kapelonis: Kubernetes Deployment Anti-patterns, part 2](https://octopus.com/blog/kubernetes-antipatterns-2), 2025-03-13). `learnkube` agrees, and gives a method: deploy a guess, run a representative load for a few days, then update the manifest ([LearnKube: Kubernetes production readiness checklist](https://learnkube.com/production-best-practices), 2026-05-06).

- **Memory:** request more than the highest use you measured, including startup. The checklist's example averages 200 MiB and spikes to 500 MiB, and "needs a 500 MiB request".
- **CPU:** request what one replica uses at the busiest load you want it to handle. The checklist says to set it "for the peak, not the average", and `kostis-kapelonis` supports that by asking how the app behaves under bursts.

**Don't size CPU from utilisation alone.** `kubernetes-blog` ran the same workload two ways. Both showed 2001m in `kubectl top`, and CPU pressure was 0.33% in one and 99.63% in the other ([Kubernetes Blog: Beyond CPU Utilization](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/), 2026-12-01). Compare CPU pressure, `container_pressure_cpu_waiting_seconds_total`, with the app's own baseline. The metric is stable from 1.36, and beta and on by default in 1.35 ([KEP-4205](https://www.kubernetes.dev/resources/keps/4205/)). Reading it can need the cluster operator's monitoring.

**Write memory with `Mi` or `Gi`.** A lowercase `m` means thousandths of a byte. The API server accepted `256m` of memory with only a warning (tested).

## Memory limit

**Set `limits.memory` equal to `requests.memory` on every container.** The two sides of the limit fail differently:

- **At the limit,** the kernel can kill a process in the container. If it's the main process, Kubernetes restarts the container according to its `restartPolicy`. The kill is reactive, so a container can briefly exceed its limit ([Kubernetes: Resource Management for Pods and Containers](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/#requests-and-limits), `kubernetes-docs`).
- **Between the request and the limit,** the app uses memory that the scheduler never counted. If the node runs short, the kubelet evicts Pods that are over their request first. If memory runs out faster than the kubelet reacts, the kernel picks a container to kill, and favours those that use the most relative to their request ([Kubernetes: Node-pressure Eviction](https://kubernetes.io/docs/concepts/scheduling-eviction/node-pressure-eviction/#node-out-of-memory-behavior), `kubernetes-docs`).

With the two equal, the app has no unreserved gap between its request and limit. This reduces its exposure to memory pressure, but doesn't prevent the kernel from killing it when the node runs out of memory.

### Does it agree with opinions/security.md?

Yes. [opinions/security.md](../opinions/security.md#memory-limit) gives the same rule, and these sources support or qualify it:

| Position                                       | Who holds it                                                                                                                                                                                                                                                  |
| ---------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A limit above the request is a risk            | `kubernetes-docs`: it "can expose the whole node to OOM issues" ([Kubernetes: Security Checklist](https://kubernetes.io/docs/concepts/security/security-checklist/#pod-security))                                                                             |
| Equal values suit an app with heavy disk I/O   | `kubernetes-docs`, as a workaround for page cache that counts as used memory ([Kubernetes: Node-pressure Eviction](https://kubernetes.io/docs/concepts/scheduling-eviction/node-pressure-eviction/#active-file-memory-is-not-considered-as-available-memory)) |
| Equal values, or a small fixed margin          | `kubernetes-blog`, in a guest post from Grafana Labs, for predictable behaviour ([Kubernetes Blog: The Case for Kubernetes Resource Limits](https://kubernetes.io/blog/2023/11/16/the-case-for-kubernetes-resource-limits/), 2023-11-16)                      |
| A limit above the request allows useful bursts | `kubernetes-docs`, in a task page ([Kubernetes: Assign Memory Resources to Containers and Pods](https://kubernetes.io/docs/tasks/configure-pod-container/assign-memory-resource/#motivation-for-memory-requests-and-limits))                                  |
| Equal for a database, a gap for a web app      | `learnkube`, in [an article from 2021](https://learnkube.com/kubernetes-autoscaling-strategies), to use nodes efficiently. It isn't the checklist, so it can't support a recommendation                                                                       |

So `kubernetes-docs` disagrees with itself. The task page explains what a gap allows, and the Kubernetes Security Checklist says what it risks. A gap is right when the operator overcommits memory on purpose, and the app tolerates eviction, such as a batch job that can restart. That exception is unsupported as a recommendation.

The Kubernetes Security Checklist also allows a limit "inferior to the request". The API refuses that: `must be less than or equal to memory limit` (tested on all four versions).

**This file's topic should hold the full rule,** because choosing the number, eviction, and runtimes all belong here. Security should keep one sentence, that a memory limit restricts what a compromised container can take from its node, and link here.

## CPU limit

**Leave `limits.cpu` out, and set an accurate `requests.cpu`.** At the limit, the kernel makes the container wait, even when the node has idle CPU. The request already gives the container its share when the node is busy.

### Where the sources disagree

**The case against a CPU limit:**

- `kubernetes-docs` asks for a memory limit on workloads, and says only that a "CPU limit might be set on sensitive workloads". It warns that CPU limits "will throttle usage and thus can have unintended effects on auto-scaling features or efficiency" ([Kubernetes: Security Checklist](https://kubernetes.io/docs/concepts/security/security-checklist/#pod-security)).
- `kubernetes-blog` measured it. Under a 500m limit, a Pod was throttled and node CPU pressure averaged 75.23%, while three quarters of the node's CPU was idle ([Kubernetes Blog: Beyond CPU Utilization](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/), 2026-12-01).
- `learnkube`'s checklist asks for a memory limit on every container, and leaves the CPU limit to "your workload and cluster setup". That supports `kubernetes-docs` in making it optional.
- **Unvetted:** A 2025 paper argues for "eschewing CPU-limits completely from latency-sensitive applications", and keeps them for background jobs ([Shetty and others: CPU-Limits kill Performance](https://arxiv.org/abs/2510.10747), 2025-10-12). Natan Yellin says "Do not use CPU limits", and to set requests instead ([Robusta: For the Love of God, Stop Using CPU Limits on Kubernetes](https://home.robusta.dev/blog/stop-using-cpu-limits), 2022-08-24). Robusta sells Kubernetes tools.

**The case for a CPU limit:**

- `kubernetes-blog`'s guest post, by Milan Plžík of Grafana Labs, calls the points against limits "totally valid". It then argues that spare CPU hides a request that's too low. The app looks fine until its neighbours change, so past performance data can't be trusted for planning ([Kubernetes Blog: The Case for Kubernetes Resource Limits](https://kubernetes.io/blog/2023/11/16/the-case-for-kubernetes-resource-limits/), 2023-11-16).
- `kostis-kapelonis` says that "all your applications (regardless of the target cluster) should have associated resource limits", for memory and CPU, because one app can starve the rest. The post doesn't discuss throttling, or what a request already protects ([Kostis Kapelonis: Kubernetes Deployment Anti-patterns, part 2](https://octopus.com/blog/kubernetes-antipatterns-2), 2025-03-13).

**Weighing them:** The starvation argument is weak once every container has a CPU request, because the request sets each one's share. The predictability argument holds, and it's a trade: steadier latency for wasted idle CPU. An app that serves requests usually gains more from the idle CPU. That weighing is this topic's judgement.

**The maintainer settled on leaving the limit out,** on 2026-12-30. The opinion has to say that `kostis-kapelonis` disagrees, and keep the two exceptions below.

### When to set one

**Set a CPU limit in these two cases only.** Each has a citable source:

| Case                                                                           | Value                                                                                                                                                        | Support                                                                                                                                                                                                                           |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| The app needs the same performance on every node                               | Equal to the request                                                                                                                                         | `kubernetes-blog`, 2023-11-16                                                                                                                                                                                                     |
| The app needs exclusive CPUs, and the operator turned on the static CPU policy | Whole CPUs, equal to the request. Every other container in the Pod, init containers and sidecars too, also needs CPU and memory limits equal to its requests | `kubernetes-docs` ([Kubernetes: Control CPU Management Policies on the Node](https://kubernetes.io/docs/tasks/administer-cluster/cpu-management-policies/#static-policy-configuration)). The class is tested, and the CPUs aren't |

A namespace's [ResourceQuota can also demand a limit](#limitrange-and-resourcequota). That's a fact about quotas, and not a case where this topic recommends one.

**If you set a limit, watch `container_cpu_cfs_throttled_periods_total`.** Average CPU use can look low while the container is throttled, as the 500m test above shows.

## Quality of service, eviction, and priority

**Don't choose a quality of service (QoS) class as a goal. Set the requests and the memory limit, and accept the class that follows.** This topic's settings give `Burstable` (tested), because `Guaranteed` also needs a CPU limit equal to the CPU request, on every container. One sidecar or init container without a CPU limit makes the whole Pod `Burstable` (tested).

That costs less than it sounds. The kubelet "does not use the pod's QoS class to determine the eviction order" ([Kubernetes: Node-pressure Eviction](https://kubernetes.io/docs/concepts/scheduling-eviction/node-pressure-eviction/#pod-selection-for-kubelet-eviction), `kubernetes-docs`). It ranks Pods by these, in order:

1. Whether use exceeds the request.
2. Pod priority.
3. How far use exceeds the request.

A `Burstable` Pod that stays under its memory request is in the same last group as a `Guaranteed` one. The class still matters in one case. When the kernel runs out of memory before the kubelet acts, it protects `Guaranteed` containers more strongly, through `oom_score_adj`.

Two pages describe this differently. The [QoS page](https://kubernetes.io/docs/concepts/workloads/pods/pod-qos/#quality-of-service-classes) says that Kubernetes evicts by class, `BestEffort` first. The eviction page is more exact, and says the class only helps "to estimate the most likely pod eviction order". `learnkube`'s checklist says that the kubelet uses the class and the time since Pods started, which matches neither page.

**Never leave a container with no requests or limits.** If no container has any, the Pod is `BestEffort` (tested), and any memory it uses exceeds its request.

**Set `priorityClassName` only to a class that the cluster's operator gives you.** A [PriorityClass](https://kubernetes.io/docs/concepts/scheduling-eviction/pod-priority-preemption/#priorityclass) belongs to the whole cluster, and Pods without one usually have priority zero. A higher priority lets the scheduler evict lower-priority Pods to make room, and a PodDisruptionBudget only limits that on a best-effort basis (`kubernetes-docs`). Priority doesn't replace a memory request: a high-priority Pod over its request can go before a low-priority Pod under its own.

## Language runtimes

**Check what the runtime reads, because a request is never passed to the app.** These are reference facts from each runtime's documentation, read on 2026-12-30, and untested:

| Runtime | Memory, from the container's limit                                                                                                                                        | CPU count                                                                                                                     | What the manifest must do                                                                                                                                                                                                                                                                                                          |
| ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| JVM 25  | Read automatically. The largest heap [defaults to 25%](https://docs.oracle.com/en/java/javase/25/docs/specs/man/java.html) of it                                          | [Detected from the container](https://docs.oracle.com/en/java/javase/25/docs/specs/man/java.html)                             | Set `-XX:MaxRAMPercentage` in `JDK_JAVA_OPTIONS`. Without a CPU limit, add [`-XX:ActiveProcessorCount`](https://docs.oracle.com/en/java/javase/25/docs/specs/man/java.html) if the node's count is too high                                                                                                                        |
| .NET    | Read automatically. The heap's hard limit [defaults to 75%](https://learn.microsoft.com/en-us/dotnet/core/runtime-config/garbage-collector#heap-hard-limit-percent) of it | [The CPU limit, rounded up](https://learn.microsoft.com/en-us/dotnet/api/system.environment.processorcount), fixed at startup | Nothing for memory. Without a CPU limit, set [`DOTNET_PROCESSOR_COUNT`](https://learn.microsoft.com/en-us/dotnet/core/compatibility/core-libraries/6.0/environment-processorcount-on-windows) if the node's count is too high                                                                                                      |
| Go      | Not read. The [garbage collector guide](https://go.dev/doc/gc-guide#Memory_limit) names `GOMEMLIMIT` as the way to set it                                                 | [The CPU limit, rounded up](https://go.dev/blog/container-aware-gomaxprocs), since Go 1.25. Never the request                 | Set `GOMEMLIMIT` below the limit. Without a CPU limit, set `GOMAXPROCS` if the node's count is too high                                                                                                                                                                                                                            |
| Node.js | [`--max-old-space-size-percentage`](https://nodejs.org/docs/latest/api/cli.html) sizes the old heap from the available memory                                             | One main thread runs JavaScript, so more than one CPU helps only with workers                                                 | Set the flag in `NODE_OPTIONS`, and leave room for memory outside the heap. It needs [22.21.0](https://nodejs.org/docs/v22.21.0/api/cli.html) or later on the 22.x line, or [24.6.0](https://nodejs.org/docs/v24.6.0/api/cli.html) or later on the 24.x line. An older release can use `--max-old-space-size`, with a value in MiB |

- **The heap isn't the whole process.** Thread stacks, buffers, and native libraries count towards the limit too, so never give the heap all of it.
- **The percentages are for you to measure.** Go's guide calls 5 to 10% of headroom a good rule of thumb. No citable source gives one for any runtime, so any number here is unsupported.
- **Leaving out the CPU limit has a cost.** A runtime then sees every CPU on the node, and can start far more threads than its request supports. Go's authors say that this matters most when the difference is large, such as 2 CPUs of a 128-core machine. That's the reason for item 4 in the list at the top.
- **Two cells come from this topic's own knowledge:** that Go doesn't read the memory limit, and that Node.js runs JavaScript on one main thread. The pages linked don't say either in those words.

This fragment of a Go container's `spec` passed inside a whole Pod (tested):

```yaml
env:
  - name: GOMEMLIMIT
    value: 230MiB # Sample value: about 90% of limits.memory
  - name: GOMAXPROCS
    value: "2" # Sample value: requests.cpu, rounded up, or more if it should burst
resources:
  requests:
    cpu: "1"
    memory: 256Mi
  limits:
    memory: 256Mi
```

## Ephemeral storage

**Don't make this an opinion yet.** `learnkube`'s checklist recommends `sizeLimit` on an `emptyDir` volume, and `ephemeral-storage` requests and limits on a container that writes a meaningful amount to disk. No other citable source recommends either, so both are unsupported, and both stay out of the template. The mechanics are `kubernetes-docs` ([Kubernetes: Local ephemeral storage](https://kubernetes.io/docs/concepts/storage/ephemeral-storage/)):

- **What counts:** the container's writable layer, its logs, and every `emptyDir` that isn't in memory. A read-only root filesystem leaves the logs and the volumes.
- **At the limit:** the kubelet evicts the whole Pod. It doesn't only restart the container.
- **Without a limit:** the node can run low on disk, and then the kubelet ranks Pods for eviction by their use.
- **When it isn't enforced:** the kubelet applies limits only on filesystem layouts that it supports, so ask the operator.

**Count a volume with `medium: Memory` in the memory limit.** Its files use the container's memory, and nothing frees them under pressure. Without a `sizeLimit`, it can grow to the Pod's memory limit ([Kubernetes: Resource Management for Pods and Containers](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/#memory-backed-emptydir)).

## Horizontal autoscaling

**Use an [`autoscaling/v2`](https://kubernetes.io/docs/reference/kubernetes-api/autoscaling/horizontal-pod-autoscaler-v2/) HPA for an app whose replicas share the load, and write down its maximum and metric.** Writing down `minReplicas` too is unsupported, because only `learnkube`'s checklist recommends it. The API sets it to 1 if you leave it out. This HPA and the Deployment below passed on all four versions:

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: web
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: web
  minReplicas: 2 # Sample value, and optional
  maxReplicas: 10 # Sample value: no more than the app's dependencies can serve
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 60 # Sample value: a percentage of requests.cpu
```

How many replicas an app needs at least belongs to the Workloads topic. Adding nodes when Pods don't fit belongs to the cluster topics.

### The metric

**Start with CPU utilisation if CPU is what the app runs out of. Otherwise, use a metric that follows the work, such as queue length.** `denis-germain` finds that an HPA on CPU and memory is "too limited", because an app can be limited by I/O, and CPU rises during startup ([Denis Germain: Kubernetes resource optimization with horizontal pod autoscaling](https://blog.zwindler.fr/en/2024/10/11/kubernetes-resource-optimization-with-horizontal-pod-autoscaling-via-custom-metrics-and-prometheus-adapter/), 2024-10-11). `learnkube`'s checklist agrees that CPU, memory, or request rate works "when" it closely matches the load, and prefers queue length for event-driven work.

- **CPU utilisation is a percentage of the request.** Changing `requests.cpu` changes when the app scales, so review the target in the same commit. The target needs room below 100%, for the time a new Pod takes to start. That second sentence is this topic's reasoning, and 60 is the documentation's example.
- **A sidecar can hide a busy container,** because the metric adds up the whole Pod. Use the [`ContainerResource`](https://kubernetes.io/docs/concepts/workloads/autoscaling/horizontal-pod-autoscale/#container-resource-metrics) metric for a Pod with more than one container. It's stable since 1.30.
- **Startup CPU can cause extra scaling.** Make the readiness probe pass only after the spike ([Kubernetes: Horizontal Pod Autoscaling](https://kubernetes.io/docs/concepts/workloads/autoscaling/horizontal-pod-autoscale/#pod-readiness-good-practices)). The Workloads topic covers probes.
- **The cluster has to serve the metric.** CPU and memory need [Metrics Server](https://github.com/kubernetes-sigs/metrics-server) or something like it. Any other metric needs an adapter that the operator installs.

**For queues and events, consider [KEDA](https://keda.sh/docs/latest/), if the operator has installed it.** `denis-germain` recommends a look at it in the post above, and `learnkube`'s checklist says it "usually works better than plain HPA" for them. It creates the HPA itself, so [never add a second one](https://keda.sh/docs/latest/reference/faq/) for the same app. KEDA 2.21 is [tested on 1.34 to 1.36](https://keda.sh/docs/latest/operate/cluster/#kubernetes-compatibility), so not on 1.37 or 1.38. Installing it belongs to a cluster topic.

### Stabilisation

**Keep the defaults until you've seen a problem.** No source recommends that, so it's unsupported, and it's this topic's judgement. By default, an HPA has no stabilisation window for scaling up, and adds at most 4 Pods or 100% of the current count every 15 seconds, whichever is more. It scales down to the highest count that it recommended in the last 300 seconds ([Kubernetes: Horizontal Pod Autoscaling](https://kubernetes.io/docs/concepts/workloads/autoscaling/horizontal-pod-autoscale/#default-behavior)). `learnkube`'s checklist recommends writing the scale-down settings out, and no other source does. That adds nothing unless the operator changed the default, because the window can be set for the whole cluster.

- **If replicas come and go,** raise `behavior.scaleDown.stabilizationWindowSeconds`.
- **If a scale-down removes too many at once,** add a `scaleDown` policy, because the default policy can remove every replica above the minimum in 15 seconds.
- **If small changes cause scaling,** set `tolerance`. It's stable from 1.37, and beta in 1.35 and 1.36.

### `spec.replicas`

**Remove `spec.replicas` from the Deployment once an HPA owns it.** `kubernetes-docs` recommends this, because every apply otherwise resets the count ([Kubernetes: Horizontal Pod Autoscaling](https://kubernetes.io/docs/concepts/workloads/autoscaling/horizontal-pod-autoscale/#migrating-deployments-and-statefulsets-to-horizontal-autoscaling)). For a new app, leave the field out from the start.

**For a running app, the way you remove it matters.** Each row started at 5 replicas, with a manifest that said 2, and gave the same result on all four versions (tested):

| Action                                                                                                                                                                              | Replicas afterwards |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------- |
| Apply again with `replicas: 2` still there                                                                                                                                          | 2                   |
| Client-side: delete the line, then `kubectl apply`                                                                                                                                  | 1                   |
| Client-side: run `kubectl apply edit-last-applied deployment/<name>`, remove `spec.replicas` from the saved configuration, and save it. Then remove it from the manifest, and apply | 5                   |
| Server-side: delete the line and apply, after something else set the count                                                                                                          | 5                   |

With server-side apply, wait until the HPA has changed the count once. If you delete the line before that, the count falls to 1 (tested, from 2).

### Scaling to zero

`minReplicas: 0` is beta and on by default from 1.37, as of 2026-12-30, so it isn't an opinion yet. It needs an object or external metric, such as queue length. A Service doesn't hold requests while no Pod runs, so it suits queue consumers, and not HTTP apps ([Kubernetes Blog: Scale Workloads to Zero with HorizontalPodAutoscaler](https://kubernetes.io/blog/2026/09/02/kubernetes-v1-37-hpa-scale-to-zero-beta/), 2026-09-02). 1.35 and 1.36 refuse it by default (tested).

## Vertical autoscaling and resizing

| Feature                                                                                                   | 1.35       | 1.36       | 1.37     | 1.38     |
| --------------------------------------------------------------------------------------------------------- | ---------- | ---------- | -------- | -------- |
| Resize a running container's CPU and memory ([KEP-1287](https://www.kubernetes.dev/resources/keps/1287/)) | Stable     | Stable     | Stable   | Stable   |
| Requests and limits for the whole Pod ([KEP-2837](https://www.kubernetes.dev/resources/keps/2837/))       | Beta, on   | Beta, on   | Beta, on | Stable   |
| Resize those Pod-level values ([KEP-5419](https://www.kubernetes.dev/resources/keps/5419/))               | Alpha, off | Beta, on   | Beta, on | Stable   |
| HPA `tolerance` ([KEP-4951](https://www.kubernetes.dev/resources/keps/4951/))                             | Beta, on   | Beta, on   | Stable   | Stable   |
| HPA to zero ([KEP-2021](https://www.kubernetes.dev/resources/keps/2021/))                                 | Alpha, off | Alpha, off | Beta, on | Beta, on |
| Memory protection by QoS class ([KEP-2570](https://www.kubernetes.dev/resources/keps/2570/))              | Alpha, off | Alpha, off | Beta, on | Beta, on |

The stages come from the [feature gates page](https://kubernetes.io/docs/reference/command-line-tools-reference/feature-gates/), read on 2026-12-30, with one correction. The page says that `tolerance` is off by default in 1.35 and 1.36. The source of [1.35.0](https://github.com/kubernetes/kubernetes/blob/66452049f3d692768c39c797b21b793dce80314e/pkg/features/kube_features.go#L1341) and [1.36.2](https://github.com/kubernetes/kubernetes/blob/24e2b02af5543d7910c2bb074c7264df5a8f0467/pkg/features/kube_features.go#L1499) turns it on, and both servers kept the field (tested).

The last row does nothing by default, even where it's on. The operator has to configure the kubelet first ([Kubernetes: Pod Quality of Service Classes](https://kubernetes.io/docs/concepts/workloads/pods/pod-qos/#memory-qos-with-cgroup-v2)).

### Vertical Pod Autoscaler

**Where the operator has installed the VPA, run it with `updateMode: "Off"`, and copy its recommendations into the manifest after a review.** The VPA isn't part of Kubernetes ([Kubernetes: Vertical Pod Autoscaling](https://kubernetes.io/docs/concepts/workloads/autoscaling/vertical-pod-autoscale/)). `learnkube`'s checklist lists this mode as one source of usage data, and `kostis-kapelonis` suggests automating the values only "once you gain confidence" in the app. Neither recommends `Off` outright, so the choice stays unsupported.

```yaml
apiVersion: autoscaling.k8s.io/v1
kind: VerticalPodAutoscaler
metadata:
  name: web
spec:
  targetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: web
  updatePolicy:
    updateMode: "Off" # Keep the quotes, because YAML can read a bare Off as false
```

This passed with the VPA project's own resource definition, from 1.7.3 on Kubernetes 1.35.0 and from 1.8.1 on the others. Without the quotes, the API server refused it (tested).

- **Never let a VPA and an HPA act on the same metric.** The [VPA's known limitations](https://github.com/kubernetes/autoscaler/blob/master/vertical-pod-autoscaler/docs/known-limitations.md) rule it out for CPU or memory. The VPA changes the request that the HPA divides by.
- **`InPlaceOrRecreate` resizes running Pods, and evicts one when it can't.** It's stable since [VPA 1.6.0](https://github.com/kubernetes/autoscaler/blob/master/vertical-pod-autoscaler/docs/features.md#in-place-updates-inplaceorrecreate). `InPlace`, which never evicts, is alpha since 1.7.0.
- **No one VPA release covers every supported Kubernetes version.** [1.8 covers 1.36 to 1.38, and 1.7 covers 1.35 to 1.37](https://github.com/kubernetes/autoscaler/blob/master/vertical-pod-autoscaler/docs/installation.md#compatibility).

### In-place resizing

**Change the Deployment's Pod template for any lasting change, and resize a Pod in place only for a temporary one.** `kubernetes-docs` calls replacing Pods through the workload "the cloud native approach" ([Kubernetes: Resource Management for Pods and Containers](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/#resizing-container-resources)). A resize changes one Pod, so its replacement gets the template's values again. The rule for when to use each is this topic's reasoning.

- **Use the `resize` subresource,** as in `kubectl patch pod <pod> --subresource resize`. A plain patch is refused (tested).
- **The QoS class can't change.** Adding a CPU limit that would make a `Burstable` Pod `Guaranteed` is refused (tested).
- **Set `resizePolicy` to `RestartContainer` for memory if the runtime reads its limit only at startup.** The Java and Python runtimes "do not support resizing memory without restart" ([Kubernetes Blog: In-Place Pod Resize Graduates to Stable](https://kubernetes.io/blog/2025/12/19/kubernetes-v1-35-in-place-pod-resize-ga/), 2025-12-19).

### Pod-level resources

**For a Pod with one container, set the resources on the container. Consider Pod-level values on 1.38 for a Pod with small or injected sidecars.** The containers then share one budget in `spec.resources`. `denis-germain` finds it useful for "lightweight sidecars or containers injected on the fly", and not revolutionary ([Denis Germain: Kubernetes 1.34 - Pod-level resources](https://blog.zwindler.fr/en/2025/11/13/kubernetes-1.34-pod-level-resources-simplifying-resource-management-when-you-have-lots-of-containers/), 2025-11-13).

It's stable only in 1.38, so don't depend on it while you support an older version. All four versions accepted a Pod that sets it (tested).

## LimitRange and ResourceQuota

**Ask the operator whether the namespace has either one, or run `kubectl describe limitrange,resourcequota`.** Both change or refuse Pods that the manifest gets right:

- **A LimitRange can add the CPU limit that you left out.** With a default CPU limit of 500m, a Pod with only a 250m request got the 500m limit, and a Pod that requested 700m was refused (tested). A container maximum with no default does the same, because Kubernetes uses the maximum as the default ([Kubernetes: Configure Minimum and Maximum CPU Constraints for a Namespace](https://kubernetes.io/docs/tasks/administer-cluster/manage-resources/cpu-constraint-namespace/#create-a-limitrange-and-a-pod), `kubernetes-docs`, and tested).
- **A ResourceQuota on `limits.cpu` refuses a Pod without a CPU limit** (tested). Changing the quota or the LimitRange is the operator's decision.
- **Under that quota, the limit has to be at least the request, and the app's extra Pods have to fit the free quota.** Pods already running with that limit are in the quota's used figure, so only the ones to come count. For example, a Pod whose app container and sidecar each have a 250m limit counts as 500m (tested). With 2 Pods running, `maxReplicas: 10`, and 3 extra Pods in a rollout, 11 more need 5.5 CPUs free. That sum is this topic's arithmetic. If they don't fit, the ways out are a lower `maxReplicas` or a larger quota.
- **An ordinary init container adds to that count only when it outweighs the containers that run later.** A quota charges the higher of two values: the app containers plus the sidecars, or the largest init container plus the sidecars listed before it ([Kubernetes: Effective Pod requests and limits](https://kubernetes.io/docs/concepts/resource-management/effective-pod-requests-limits/#calculating-effective-requests-and-limits), `kubernetes-docs`, and tested).
- **The Deployment still succeeds when its Pods are refused.** Check it with `kubectl describe`, because the error is on the ReplicaSet and the Deployment's status ([Kubernetes: Resource Quotas](https://kubernetes.io/docs/concepts/policy/resource-quotas/), `kubernetes-docs`).
- **A rollout and an HPA both need spare quota,** for the extra Pods that they create. A quota counts the sum over every Pod in the namespace, so one Pod with a limit as large as the quota blocks the rest. That follows from how a quota counts Pods. No rollout or HPA ran here.

## The Deployment

This is the Deployment that the HPA above scales. It keeps the security settings from [templates/deployment/web.yaml](../templates/deployment/web.yaml), and leaves out the parts that this topic doesn't change:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
spec: # No replicas, because the HorizontalPodAutoscaler sets the count
  selector:
    matchLabels:
      app.kubernetes.io/name: web
  template:
    metadata:
      labels:
        app.kubernetes.io/name: web
    spec:
      automountServiceAccountToken: false
      securityContext:
        runAsNonRoot: true
        runAsUser: 10001
        runAsGroup: 10001
        seccompProfile:
          type: RuntimeDefault
      containers:
        - name: web
          image: registry.example.com/web:v1.42.0
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities:
              drop: [ALL]
          resources:
            requests:
              cpu: 250m # Sample value: what one replica uses at its busiest
              memory: 256Mi # Sample value: above the highest use you measured
            limits:
              memory: 256Mi # Keep it equal to the request
          volumeMounts:
            - name: tmp
              mountPath: /tmp
      volumes:
        - name: tmp
          emptyDir: {}
```

**What the template should gain:**

| Addition                                            | Suits     | Support                                        |
| --------------------------------------------------- | --------- | ---------------------------------------------- |
| Comments that say how to choose each request        | Every app | `kostis-kapelonis` and `learnkube`'s checklist |
| A comment that the CPU limit is left out on purpose | Every app | `kubernetes-docs`, settled by the maintainer   |

**What stays out of the template:**

| Setting                                 | Where it goes                                          |
| --------------------------------------- | ------------------------------------------------------ |
| The HPA, and removing `replicas`        | The opinion only, because the template suits every app |
| Runtime variables, such as `GOMEMLIMIT` | The opinion only, because each suits one runtime       |
| `sizeLimit` and `ephemeral-storage`     | Nowhere yet, because each needs a second source        |

## Dry-run results

The API servers came from envtest, through controller-runtime 0.25.3, at the versions that `just dry-run-templates` uses. All four ran on one machine, on free ports, and were stopped afterwards. This machine has no container runtime, so nothing ran in a Pod.

| Check                                                                                  | 1.35.0        | 1.36.2        | 1.37.0        | 1.38.0        |
| -------------------------------------------------------------------------------------- | ------------- | ------------- | ------------- | ------------- |
| The Deployment and the HPA, strict server-side dry run                                 | Passed        | Passed        | Passed        | Passed        |
| The VPA, with the project's resource definition                                        | Passed        | Passed        | Passed        | Passed        |
| The Go fragment, inside a whole Pod                                                    | Passed        | Passed        | Passed        | Passed        |
| The Pod below, with a memory limit under its request                                   | Refused       | Refused       | Refused       | Refused       |
| A Pod with a sidecar or init container that has no CPU limit, in place of `Guaranteed` | `Burstable`   | `Burstable`   | `Burstable`   | `Burstable`   |
| A container maximum in a LimitRange, with no default, added as the CPU limit           | Added         | Added         | Added         | Added         |
| A Pod without a CPU limit, under a quota on `limits.cpu`                               | Refused       | Refused       | Refused       | Refused       |
| Quota charge for seven Pods with init containers and sidecars                          | As documented | As documented | As documented | As documented |
| The HPA as `autoscaling/v2beta2`                                                       | Refused       | Refused       | Refused       | Refused       |
| An HPA with `minReplicas: 0` on CPU                                                    | Refused       | Refused       | Refused       | Refused       |
| An HPA with `minReplicas: 0` on an external metric                                     | Refused       | Refused       | Accepted      | Accepted      |
| An HPA with `tolerance`                                                                | Accepted      | Accepted      | Accepted      | Accepted      |
| Pod-level resources                                                                    | Accepted      | Accepted      | Accepted      | Accepted      |
| Resizing a container through the subresource                                           | Accepted      | Accepted      | Accepted      | Accepted      |
| Resizing Pod-level resources through the subresource                                   | Refused       | Accepted      | Accepted      | Accepted      |

The two resize rows used a made-up node with no kubelet, so they show only that the API accepts the change. For the last one, the node also had to declare the feature in its status. The quota checks started from a status that the test wrote, because envtest runs no controllers. The API server then added each Pod's charge itself. With a 300m app container and a 200m sidecar:

- An ordinary 900m init container after the sidecar made the charge 1100m.
- The same init container before the sidecar made it 900m.
- With no init container, it was 500m.

Every version refuses this Pod:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: refused
spec:
  containers:
    - name: web
      image: registry.example.com/web:v1.42.0
      resources:
        requests:
          memory: 256Mi
        limits:
          memory: 128Mi
```

**What's untested, and what would test it:**

| Claim                                                                 | Test                                                                          |
| --------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| A container is killed at its memory limit                             | On kind, a Pod that allocates past its limit, then its `lastState`            |
| CPU is shared by request, and a limit throttles on an idle node       | On kind, two busy Pods on one node, then one with a limit, reading `cpu.stat` |
| Pods over their memory request are evicted first                      | A virtual machine as the node, because a kind node shares the host's memory   |
| Each runtime reads the values in the table                            | On kind, one Pod for each runtime that prints its heap limit and CPU count    |
| A Pod is evicted at its `ephemeral-storage` limit or `sizeLimit`      | On kind, a Pod that writes past each one                                      |
| The HPA scales, waits 300 seconds, and leaves the replica count alone | On kind with Metrics Server, under load, with a second `kubectl apply`        |
| A running container resizes without a restart                         | On kind, a patch to the `resize` subresource, then `restartCount`             |

## Advisories

Checked on 2026-12-30, in the [GitHub Advisory Database](https://github.com/advisories) and each project's own advisories:

- **VPA 1.8.1 and 1.7.3, and Metrics Server 0.9.2:** none published.
- **KEDA 2.21.2:** 13 published, and none lists 2.21.2 as affected. [GHSA-2888-9c3p-wjq9](https://github.com/kedacore/keda/security/advisories/GHSA-2888-9c3p-wjq9) (medium) affects versions up to 2.21.1, and names no fixed version. [CVE-2026-77524](https://github.com/kedacore/keda/security/advisories/GHSA-637c-6jxx-4rwm) (critical) let a namespace administrator take over the cluster, and 2.21.0 fixed it.
- **Kubernetes:** no recent entry in the [official CVE feed](https://kubernetes.io/docs/reference/issues-security/official-cve-feed/) names resource limits or autoscaling. [CVE-2026-124275](https://github.com/kubernetes/kubernetes/issues/144789) (high) lets a user who can create a custom resource definition run code in the API server. It affects 1.35 up to 1.35.11, 1.36 up to 1.36.7, and 1.37 up to 1.37.3, and it's the operator's to patch.

## Where the evidence is thin

- **Leaving out the CPU limit** rests on two pages. `kubernetes-docs` makes the limit optional and warns about throttling, and `kubernetes-blog` measures the throttling. Neither says "don't set one". Two citable sources argue for a limit.
- **Sizing CPU at the peak** has `learnkube`'s checklist in so many words, and `kostis-kapelonis` for looking at bursts. An older `learnkube` article says to match the average for a web app, and it can't support a recommendation.
- **`sizeLimit` and `ephemeral-storage`** have only `learnkube`'s checklist.
- **Keeping the HPA's default stabilisation** has no source.
- **An HPA's `minReplicas`** has only `learnkube`'s checklist as a reason to write it down. The API requires `maxReplicas` anyway.
- **The VPA's `Off` mode** has no source that recommends it outright.
- **Every number for a runtime's heap** has no citable source.
- **The utilisation target** has no source. The documentation's CPU examples use 50 and 60.
- **The order of the six recommendations** is unsupported.
- **Some of `learnkube`'s checklist is out of date.** It says that an HPA can't scale to zero on its own, which 1.37 changed. Its account of eviction order doesn't match the documentation.

## Settled decisions

The maintainer settled these on 2026-12-30, for `resolve-research` to follow:

1. **CPU limits:** leaving `limits.cpu` out is the opinion. Keep two exceptions: the same performance on every node, and exclusive CPUs. A ResourceQuota that demands a limit is a fact to state, and not an exception. Say that `kostis-kapelonis` disagrees.
2. **The memory rule:** the full rule goes in `opinions/resources.md`. `opinions/security.md` keeps one sentence and a link to it.
3. **`learnkube`:** follow [the roster note](../AWESOME-HUMANS.md#learnkube-citable). Never cite its article on setting requests and limits.
4. **Ephemeral storage:** `sizeLimit` and `ephemeral-storage` wait for a second citable source. Leave them out of the opinion and the template.
5. **The HPA:** explain it in the opinion only. The template keeps `replicas`, and ships no HPA.
6. **KEDA:** give it one line in the opinion. Installing it belongs to a cluster topic.

## What this reveals about the repository

- **No opinion covers this topic.** Recommend `resolve-research`, to create `opinions/resources.md`, shorten the Memory limit section of `opinions/security.md`, and update the template's comments.
- **`vet-source` candidates:**
  - Any source that recommends limits on ephemeral storage would settle decision 4. This run found none.
  - The authors of the CPU limits paper would add direct evidence for leaving the limit out. One paper isn't two years of writing, so admission is unlikely.
  - Natan Yellin would add the plainest statement of the same position. Robusta's product would need a usage limit.
  - The Go blog and garbage collector guide need no vetting for facts about Go. Vetting would let them support the headroom figure.
- **`kubernetes-docs` has two errors to report upstream:** the default for `HPAConfigurableTolerance` in 1.35 and 1.36, and the checklist's memory limit below the request.
