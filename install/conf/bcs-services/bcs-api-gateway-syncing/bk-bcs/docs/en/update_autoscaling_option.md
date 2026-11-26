### Description

Update ClusterAutoScalingOption (full update)

Update ClusterAutoscalingOption. Each ClusterAutoScalingOption corresponds to one cluster and is indexed by clusterID. Suitable for scenarios where an agent needs to perform write operations or modify resources. The required path parameters and request body must be provided. The result can be used to determine whether the operation succeeded.

### Method and Path

`PUT /clustermanager/v1/autoscalingoption/{clusterID}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| clusterID | path | string | Yes | Cluster ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| module | object | No | ModuleInfo: business module information, mainly used for node module transfer |
| module.scaleInBizID | string | No | CC business ID of the scaled-down nodes, defaults to the business ID of the cluster |
| module.scaleOutBizID | string | No | CC business ID of the scaled-up nodes, defaults to the business ID of the cluster |
| module.scaleInModuleID | string | No | CC module ID, the module that nodes scaled down by CA are transferred to |
| module.scaleOutModuleID | string | No | CC module ID, the module that nodes scaled up by CA are transferred to |
| module.scaleInModuleName | string | No | CC module name, the module that nodes scaled down by CA are transferred to |
| module.scaleOutModuleName | string | No | CC module name, the module that nodes scaled up by CA are transferred to |
| updater | string | Yes | Updater |
| webhook | object | No |  |
| webhook.mode | string | No | CA webhook mode (currently only Web mode is supported in the product) |
| webhook.token | string | No | Token for CA webhook mode |
| webhook.server | string | No | Server configuration for CA webhook mode |
| expander | string | No | expander: scale-up algorithm, random (default), least-waste, most-pods, priority |
| provider | string | No | Feature implementation mode |
| projectID | string | Yes | Unique BCS project identifier, a 32-character hexadecimal string (such as an MD5). Difference from projectCode: projectID is the internal API identifier, while projectCode is the human-readable project code. |
| scanInterval | integer | No | scan-interval: auto scaling check interval, in seconds, default 10 |
| onlyUpdateInfo | boolean | No | Only update the CA component configuration without triggering the flow |
| scaleDownDelay | integer | No | How long after cluster scale-up before scale-down is evaluated, default 10 minutes |
| scaleUpFromZero | boolean | No | scale-up-from-zero: allow auto scale-up when there are no ready nodes |
| isScaleDownEnable | boolean | No | scale-down-enabled: whether node scale-down is allowed |
| maxEmptyBulkDelete | integer | No | max-empty-bulk-delete: maximum number of nodes scaled down at a time |
| newPodScaleUpDelay | integer | No | newPodScaleUpDelay: how long after a new pod is created before CA is triggered, default 0 |
| bufferResourceRatio | integer | No | buffer-resource-ratio: resource threshold percentage that triggers scale-up; scale-up is triggered when cluster resource usage exceeds this value, default 100 |
| okTotalUnreadyCount | integer | No | ok-total-unready-count: number of unready nodes allowed |
| maxNodeProvisionTime | integer | No | max-node-provision-time: maximum time to wait for a node to be provisioned, in seconds, default 900 |
| scaleDownUnreadyTime | integer | No | scale-down-unready-time: wait time before scaling down unready nodes, in seconds |
| scaleDownUnneededTime | integer | No | scale-down-unneeded-time: wait time before scale-down; a node is scaled down after being idle for this many consecutive minutes, default 10 minutes |
| bufferResourceCpuRatio | integer | No | bufferResourceCpuRatio: resource threshold percentage that triggers scale-up; scale-up is triggered when cluster CPU usage exceeds this value, default 100 |
| bufferResourceMemRatio | integer | No | bufferResourceMemRatio: resource threshold percentage that triggers scale-up; scale-up is triggered when cluster memory usage exceeds this value, default 100 |
| scaleDownDelayAfterAdd | integer | No | scale-down-delay-after-add: interval after scale-up before scale-down is evaluated, in seconds |
| skipNodesWithSystemPods | boolean | No | Ignore nodes with pods in kube-system that are not managed by a DaemonSet, default false |
| maxGracefulTerminationSec | integer | No | max-graceful-termination-sec: maximum time to wait for pods to exit during scale-down |
| maxTotalUnreadyPercentage | integer | No | max-total-unready-percentage: percentage of unready nodes among all cluster nodes; auto scale-up stops when exceeded |
| scaleDownDelayAfterDelete | integer | No | scale-down-delay-after-delete: interval between two consecutive scale-downs, in seconds |
| skipNodesWithLocalStorage | boolean | No | Ignore nodes with local storage, default false |
| scaleDownDelayAfterFailure | integer | No | scale-down-delay-after-failure: retry interval after a scale-down failure, in seconds |
| ignoreDaemonSetsUtilization | boolean | No | Ignore DaemonSet resources in the calculation |
| unregisteredNodeRemovalTime | integer | No | How long cluster-autoscaler waits before deleting nodes that are not registered in Kubernetes, default 30 minutes |
| expendablePodsPriorityCutoff | integer | No | Pending pods with a priority lower than this value do not trigger scale-up and are killed directly during scale-down, default -10 |
| scaleDownUtilizationThreahold | integer | No | scale-down-utilization-threshold: resource threshold that triggers scale-down; a node is considered idle when its usage is below this percentage, default 50 |
| scaleDownGpuUtilizationThreshold | integer | No | scale-down-gpu-utilization-threshold: resource threshold (GPU) that triggers scale-down; a node is considered idle when its usage is below this percentage, default 50 |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/autoscalingoption/{clusterID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "projectID": "",
  "updater": ""
}'
```
