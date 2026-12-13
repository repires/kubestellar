# Getting Started on Windows (native cmd and PowerShell)

### Note for Windows users: native setup without WSL

This page gives Windows-native instructions for creating the same demo system described in [Getting Started](get-started.md): one `kind` cluster hosting KubeFlex, plus two `kind` workload clusters registered with the hub.

The commands run in either Command Prompt (`cmd`) or PowerShell. No WSL, Git Bash, or other POSIX shell is needed. Where the two shells differ, both versions are shown.

The automated demo script (`create-kubestellar-demo-env.sh`) and the prerequisite checker (`check_pre_req.sh`) are bash scripts and do not run natively on Windows. This page therefore covers the manual setup path, with native replacements for each bash-only step, and manual version checks in place of the checker script.

### Prerequisites

Install the following tools, then make sure each executable is on your `PATH`.

- **Docker Desktop** (or another Docker engine that works with `kind`), client version 20 or higher. Install from [docker.com](https://www.docker.com/products/docker-desktop) and start it before you continue.
- **kubectl**, version 1.29 or higher. Install with `winget install Kubernetes.kubectl`, or follow the [official kubectl installation instructions](https://kubernetes.io/docs/tasks/tools/).
- **helm**, version 3 or higher. Install with `winget install Helm.Helm`, or follow the [Helm installation guide](https://helm.sh/docs/intro/install/).
- **kind**, version 0.20 or higher. Download the Windows binary from the [kind releases page](https://github.com/kubernetes-sigs/kind/releases) and put `kind.exe` in a folder on your `PATH`.
- **kubeflex** (`kflex`), version 0.8.0 or higher. Follow the [KubeFlex installation instructions](https://github.com/kubestellar/kubeflex/blob/main/docs/users.md#installation) and put the `kflex.exe` binary in a folder on your `PATH`.
- **OCM CLI (`clusteradm`)**, version 0.10 or higher and less than 0.11. Download the Windows binary from the [clusteradm releases page](https://github.com/open-cluster-management-io/clusteradm/releases) and put `clusteradm.exe` in a folder on your `PATH`; see also the [prerequisites page](pre-reqs.md).

To add a folder such as `C:\tools\kflex` to your user `PATH` from PowerShell:

```powershell
$p = [Environment]::GetEnvironmentVariable('Path', 'User')
[Environment]::SetEnvironmentVariable('Path', "$p;C:\tools\kflex", 'User')
```

In `cmd`, add the folder with the graphical **Environment Variables** dialog (`sysdm.cpl` → **Advanced** → **Environment Variables**), then open a new shell so the change takes effect.

Check the installed versions (works the same in `cmd` and PowerShell):

```shell
docker --version
kubectl version --client
helm version
kind version
kflex version
clusteradm version
```

### Cleanup from previous runs

If you ran this setup before, remove the old clusters first. These commands are the same in both shells:

```shell
kind delete cluster --name kubeflex
kind delete cluster --name cluster1
kind delete cluster --name cluster2
kubectl config delete-context cluster1
kubectl config delete-context cluster2
```

### Set the version as a variable

Command Prompt:

```cmd
set kubestellar_version={{ config.ks_latest_release }}
```

PowerShell:

```powershell
$kubestellar_version = "{{ config.ks_latest_release }}"
```

### Create a kind cluster to host KubeFlex

On Linux this step runs a bash script that writes a kind configuration file and creates the cluster. Natively, save the following configuration as `kind-config.yaml` in your working folder, replacing `<windows-user>` with your Windows user name (forward slashes, as shown):

```yaml
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
nodes:
- role: control-plane
  image: kindest/node:v{{ config.k8s_version }}
  extraPortMappings:
  - containerPort: 443
    hostPort: 9443
    listenAddress: "127.0.0.1"
  extraMounts:
  - hostPath: "C:/Users/<windows-user>"
    containerPath: "/tmp/host-home"
    readOnly: false
    # propagation: Bidirectional (not supported on Windows)
```

> **Note:** kind needs access to that folder from Docker Desktop. If cluster creation fails with a mount error, open Docker Desktop **Settings → Resources → File sharing** and make sure the folder is shared.

Then create the cluster (same command in both shells; run it from the folder that contains `kind-config.yaml`):

```shell
kind create cluster --name kubeflex --config kind-config.yaml
```

### Use the Core Helm chart to initialize KubeFlex and create ITS and WDS

PowerShell (single quotes keep the JSON intact):

```powershell
helm upgrade --install ks-core oci://ghcr.io/kubestellar/kubeflex/core-chart `
    --version "$kubestellar_version" `
    --set-json ITSes='[{"name":"its1"}]' `
    --set-json WDSes='[{"name":"wds1"},{"name":"wds2","type":"host"}]' `
    --set verbosity.default=5
```

Command Prompt (escaped double quotes are required here, because `cmd` does not treat single quotes specially):

```cmd
helm upgrade --install ks-core oci://ghcr.io/kubestellar/kubeflex/core-chart --version "%kubestellar_version%" --set-json ITSes="[{\"name\":\"its1\"}]" --set-json WDSes="[{\"name\":\"wds1\"},{\"name\":\"wds2\",\"type\":\"host\"}]" --set verbosity.default=5
```

> **Note:** The chart above is the KubeStellar core chart; if your copy of this page shows a different OCI path, keep the path and quoting style from your version and only adapt the quoting to your shell.

That command prints notes about how to get kubeconfig contexts named `its1`, `wds1`, and `wds2` defined. Follow those notes, because the steps that follow use those contexts. Then run (same in both shells):

```shell
kubectl config use-context kind-kubeflex
kflex ctx --set-current-for-hosting
kflex ctx --overwrite-existing-context wds1
kflex ctx --overwrite-existing-context wds2
kflex ctx --overwrite-existing-context its1
```

Wait for the ITS to be fully initialized. In PowerShell, use single quotes around the `jsonpath` argument, as in the Linux instructions:

```powershell
kubectl --context kind-kubeflex wait controlplane.tenancy.kflex.kubestellar.org/its1 --for 'jsonpath={.status.postCreateHooks.its-hub-init}=true' --timeout 90s
kubectl --context kind-kubeflex wait -n its1-system job.batch/its-hub-init --for condition=Complete --timeout 150s
kubectl --context kind-kubeflex wait controlplane.tenancy.kflex.kubestellar.org/its1 --for 'jsonpath={.status.postCreateHooks.install-status-addon}=true' --timeout 90s
kubectl --context kind-kubeflex wait -n its1-system job.batch/install-status-addon --for condition=Complete --timeout 150s
```

In Command Prompt, use double quotes instead, because `cmd` passes single quotes through literally:

```cmd
kubectl --context kind-kubeflex wait controlplane.tenancy.kflex.kubestellar.org/its1 --for "jsonpath={.status.postCreateHooks.its-hub-init}=true" --timeout 90s
kubectl --context kind-kubeflex wait -n its1-system job.batch/its-hub-init --for condition=Complete --timeout 150s
kubectl --context kind-kubeflex wait controlplane.tenancy.kflex.kubestellar.org/its1 --for "jsonpath={.status.postCreateHooks.install-status-addon}=true" --timeout 90s
kubectl --context kind-kubeflex wait -n its1-system job.batch/install-status-addon --for condition=Complete --timeout 150s
```

### Create and register two workload execution clusters

Note that `kind` does not support three or more concurrent clusters unless you raise some limits, as described in the [kind known issue](https://kind.sigs.k8s.io/docs/user/known-issues#pod-errors-due-to-too-many-open-files).

PowerShell:

```powershell
$flags = '--force-internal-endpoint-lookup'   # set to '' if KubeStellar runs on OpenShift
foreach ($cluster in 'cluster1', 'cluster2') {
    kind create cluster --name $cluster
    kubectl config rename-context "kind-$cluster" $cluster
    $join = (clusteradm --context its1 get token | Select-String '^clusteradm join').Line
    $join = $join.Replace('<cluster_name>', $cluster)
    Invoke-Expression "$join --context $cluster --singleton $flags"
}
```

Command Prompt: create the clusters first, then run the join command for each cluster by hand, so you can check the command before it runs.

```cmd
kind create cluster --name cluster1
kind create cluster --name cluster2
kubectl config rename-context kind-cluster1 cluster1
kubectl config rename-context kind-cluster2 cluster2
clusteradm --context its1 get token | findstr "^clusteradm join"
```

The last command prints a `clusteradm join` command with `<cluster_name>` as a placeholder. Replace `<cluster_name>` with the cluster name (`cluster1`, then again for `cluster2`), append ` --context cluster1 --singleton --force-internal-endpoint-lookup` (adjust the context and omit the last flag if KubeStellar runs on OpenShift), and run the resulting line.

The `clusteradm` command grabs a token from the hub (`its1` context) and constructs the command to register the new cluster as a managed cluster on the OCM hub.

Repeatedly issue the following command until the certificate signing requests (CSR) for both `cluster1` and `cluster2` are present. It can take a little while for the CSRs to appear after the join commands, so wait a few seconds and try again if you do not see them immediately. The CSR condition is supposed to be `Pending` until you approve them in the next step:

```shell
kubectl --context its1 get csr
```

PowerShell loop that checks every 10 seconds until both CSRs are present:

```powershell
while ($true) {
    kubectl --context its1 get csr
    if ((kubectl --context its1 get csr | Select-String Pending).Count -ge 2) {
        'Both CSRs found.'
        break
    }
    'Waiting for CSRs to appear...'
    Start-Sleep -Seconds 10
}
```

Command Prompt loop (stop it with Ctrl+C once both CSRs show as `Pending`):

```cmd
:waitcsr
kubectl --context its1 get csr
timeout /t 10 /nobreak >nul
goto waitcsr
```

Once the CSRs are created, approve them to complete the cluster registration (same in both shells):

```shell
clusteradm --context its1 accept --clusters cluster1
clusteradm --context its1 accept --clusters cluster2
```

Check the new clusters are in the OCM inventory and label them (same in both shells):

```shell
kubectl --context its1 get managedclusters
kubectl --context its1 label managedcluster cluster1 location-group=edge name=cluster1
kubectl --context its1 label managedcluster cluster2 location-group=edge name=cluster2
```

### Variables for running the example scenarios

**Important**: Before moving on to the example scenarios, set the following variables so the scenario commands know which contexts and labels to use.

Command Prompt:

```cmd
set host_context=kind-kubeflex
set its_cp=its1
set its_context=its1
set wds_cp=wds1
set wds_context=wds1
set wec1_name=cluster1
set wec2_name=cluster2
set wec1_context=%wec1_name%
set wec2_context=%wec2_name%
set label_query_both=location-group=edge
set label_query_one=name=cluster1
```

PowerShell:

```powershell
$host_context = 'kind-kubeflex'
$its_cp = 'its1'
$its_context = 'its1'
$wds_cp = 'wds1'
$wds_context = 'wds1'
$wec1_name = 'cluster1'
$wec2_name = 'cluster2'
$wec1_context = $wec1_name
$wec2_context = $wec2_name
$label_query_both = 'location-group=edge'
$label_query_one = 'name=cluster1'
```

**Note**: These values match the setup described on this page. If your setup differs, adjust them accordingly. The example scenarios are written for a POSIX shell; in PowerShell the variable assignments above already use PowerShell syntax, and most plain `kubectl` commands from the scenarios run unchanged.

## Exercise KubeStellar

Now that your system is running, proceed to [Scenario 1 in the example scenarios](example-scenarios.md#scenario-1-multi-cluster-workload-deployment-with-kubectl) and/or other examples on that page, after defining the variables from the previous section.

## Troubleshooting

Check the [troubleshooting page](troubleshooting.md) for known problems. If you use WSL instead of this native setup, also see the [known issue about running as root on WSL](knownissue-helm-ghcr.md).
