# Local k8s + Agones — getting a Ready Fleet

This walkthrough stands up a `kind` cluster, installs Agones, and gets a
`prophunt` Fleet to a Ready state on your laptop. End-to-end it takes
~5 minutes the first time.

## Prerequisites

```bash
# macOS, via Homebrew
brew install kind helm kubectl
```

`docker` (or OrbStack) must be running — `kind` provisions its nodes as
docker containers.

## 1. Create a kind cluster

```bash
kind create cluster --name prophunt-dev
kubectl config use-context kind-prophunt-dev
```

Verify:
```bash
kubectl get nodes
# NAME                          STATUS   ROLES           AGE   VERSION
# prophunt-dev-control-plane    Ready    control-plane   ...   v1.x.x
```

## 2. Install Agones

```bash
helm repo add agones https://agones.dev/chart/stable
helm repo update
helm install agones --namespace agones-system --create-namespace \
  --set "agones.featureGates=" \
  agones/agones
```

Wait for the Agones controller to be Ready:
```bash
kubectl -n agones-system rollout status deploy/agones-controller --timeout=180s
kubectl -n agones-system get pods
```

## 3. Provide a `prophunt-gameserver:dev` image

You have two options.

### Option A — Real Unity build (production path)

Follow `docs/server-build.md`, then:
```bash
./gameserver/build.sh gameserver/build/
kind load docker-image prophunt-gameserver:dev --name prophunt-dev
```

### Option B — Stand-in image for verifying the manifests

Until you have a Unity build, borrow Agones' own example server under the
expected tag. It speaks the Agones SDK protocol so the Fleet will reach
Ready, and it listens on UDP 7777, so allocation works end-to-end. It is
NOT a Prop Hunt game server — clients won't get a real game from it.

```bash
docker pull us-docker.pkg.dev/agones-images/examples/simple-game-server:0.36
docker tag us-docker.pkg.dev/agones-images/examples/simple-game-server:0.36 prophunt-gameserver:dev
kind load docker-image prophunt-gameserver:dev --name prophunt-dev
```

> **Apple Silicon caveat:** the `simple-game-server` image is amd64 only
> and won't load into an arm64 kind node. Three workarounds: (a) recreate
> the kind cluster pinned to an amd64 node image (slow via QEMU), (b) run
> kind on a Linux x86_64 box, or (c) build a tiny Go stub yourself —
> 40 lines using `agones.dev/agones/sdks/go` (Connect / Ready / Health /
> Shutdown + UDP echo on 7777). The arm64 stub builds in seconds and
> tags identically.

## 4. Apply the manifests

```bash
kubectl apply -f deploy/agones/
```

This applies `fleet.yaml` and `fleet-autoscaler.yaml`. Don't apply
`gameserver.yaml` directly — it's a single-instance template and the
Fleet manages its own GameServers.

Watch the Fleet roll to Ready:
```bash
kubectl get fleet prophunt -w
# NAME       SCHEDULING   DESIRED   CURRENT   ALLOCATED   READY     AGE
# prophunt   Packed       5         5         0           5         60s
```

And the underlying GameServers:
```bash
kubectl get gameservers
# NAME              STATE     ADDRESS         PORT    NODE                          AGE
# prophunt-7q2vp    Ready     172.18.0.2      7421    prophunt-dev-control-plane    50s
# prophunt-bvzl8    Ready     172.18.0.2      7895    prophunt-dev-control-plane    50s
# ...
```

## 5. Allocate one GameServer

```bash
kubectl create -f - <<EOF
apiVersion: allocation.agones.dev/v1
kind: GameServerAllocation
metadata:
  generateName: prophunt-
spec:
  selectors:
  - matchLabels:
      agones.dev/fleet: prophunt
EOF
```

Output:
```
gameserverallocation.allocation.agones.dev/prophunt-xxxxx created
```

The selected GameServer transitions to `Allocated`. Inspect its
connection details:
```bash
kubectl get gameservers -l agones.dev/fleet=prophunt -o jsonpath='{range .items[?(@.status.state=="Allocated")]}{.metadata.name}{"\t"}{.status.address}{":"}{.status.ports[0].port}{"\n"}{end}'
# prophunt-7q2vp     172.18.0.2:7421
```

The autoscaler immediately spins up a replacement so the Ready buffer is
restored.

## 6. Connect from a Unity client (manual)

Out of scope for Claude — open the Unity client, point its FishNet
NetworkManager at the `address:port` printed above, and connect.

## 7. Tear down

```bash
kubectl delete -f deploy/agones/
helm uninstall agones --namespace agones-system
kind delete cluster --name prophunt-dev
```

## Verified locally

`kubectl apply -f deploy/agones/` on a fresh `kind` cluster (Apple
Silicon, OrbStack docker, single-node, ~28 GB ephemeral-storage)
produced:

```
NAME                                         STATE   ADDRESS        PORT   NODE                         AGE
gameserver.agones.dev/prophunt-lgg8p-hvd5b   Ready   192.168.97.2   7053   prophunt-dev-control-plane   60s
gameserver.agones.dev/prophunt-lgg8p-wj9bv   Ready   192.168.97.2   7628   prophunt-dev-control-plane   55s
gameserver.agones.dev/prophunt-standalone    Ready   192.168.97.2   7223   prophunt-dev-control-plane   50s
```

The Fleet rolled to 2 Ready (autoscaler `bufferSize: 2`) within ~60s
of apply. After a `GameServerAllocation`, the selected GameServer
transitioned to Allocated and a fresh Ready replacement spawned within
a couple of seconds:

```
NAME                   STATE       ADDRESS        PORT   AGE
prophunt-lgg8p-7hdnj   Ready       192.168.97.2   7001   1s
prophunt-lgg8p-hvd5b   Allocated   192.168.97.2   7053   3h9m
prophunt-lgg8p-wj9bv   Ready       192.168.97.2   7628   3h8m
```

### Gotchas hit during the local verify

- **`agones-controller` and `agones-extensions` request 2 replicas with
  pod anti-affinity** — on a single-node kind cluster one replica stays
  Pending. Harmless: the Running replica handles all traffic.
- **`agones-extensions` requests `10100Mi` of ephemeral-storage by default**
  — the kind node only has ~28 GB, of which ~70% is already reserved by
  the time you load images. If the extensions pod stays Pending with
  `Insufficient ephemeral-storage`, patch it down:
  ```bash
  kubectl -n agones-system patch deploy agones-extensions --type='json' \
    -p='[{"op":"remove","path":"/spec/template/spec/containers/0/resources/requests/ephemeral-storage"},
         {"op":"remove","path":"/spec/template/spec/containers/0/resources/limits/ephemeral-storage"}]'
  ```
  This is unnecessary on a real cluster — only a kind/minikube concern.
- The `agones-allocator` API briefly returns `503 ServiceUnavailable`
  while the extensions webhook is restarting; retry after ~10 s.
