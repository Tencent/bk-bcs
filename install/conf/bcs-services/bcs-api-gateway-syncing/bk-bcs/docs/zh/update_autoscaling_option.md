### 描述

更新ClusterAutoScalingOption, 该接口为全量更新

更新ClusterAutoscalingOption，一个ClusterAutoScalingOption对应一个集群，索引信息为clusterID。适用于 Agent 需要执行写操作或修改资源的场景。需要提供必要的路径参数和请求体。返回结果可用于判断操作是否成功。

### 请求方法与路径

`PUT /clustermanager/v1/autoscalingoption/{clusterID}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| clusterID | path | string | 是 | 集群 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| module | object | 否 | ModuleInfo 业务模块信息,主要涉及到节点模块转移 |
| module.scaleInBizID | string | 否 | 缩容节点CC业务ID, 默认是集群所属业务ID |
| module.scaleOutBizID | string | 否 | 扩容节点CC业务ID, 默认是集群所属业务ID |
| module.scaleInModuleID | string | 否 | CC模块ID,CA缩容节点转移模块 |
| module.scaleOutModuleID | string | 否 | CC模块ID,CA扩容节点转移模块 |
| module.scaleInModuleName | string | 否 | CC模块名称,CA缩容节点转移模块 |
| module.scaleOutModuleName | string | 否 | CC模块名称,CA扩容节点转移模块 |
| updater | string | 是 | 更新人 |
| webhook | object | 否 |  |
| webhook.mode | string | 否 | CA webhook模式(目前产品化仅支持Web模式) |
| webhook.token | string | 否 | CA webhook模式token |
| webhook.server | string | 否 | CA webhook模式server配置信息 |
| expander | string | 否 | expander,扩容算法，（默认）random, least-waste, most-pods, priority |
| provider | string | 否 | 特性实现模式 |
| projectID | string | 是 | BCS 项目唯一标识，32 位十六进制字符串（如 MD5）。与 projectCode 区别：projectID 为 API 内部标识，projectCode 为人类可读的项目英文编码。 |
| scanInterval | integer | 否 | scan-interval,自动扩缩容检测时间间隔，单位为秒，默认为 10 |
| onlyUpdateInfo | boolean | 否 | 仅更新CA组件配置参数信息,不触发流程 |
| scaleDownDelay | integer | 否 | 集群扩容后多长时间开始判定缩容，默认10分钟 |
| scaleUpFromZero | boolean | 否 | scale-up-from-zero,允许自动扩容（没有 ready 节点时） |
| isScaleDownEnable | boolean | 否 | scale-down-enabled,是否允许缩容节点 |
| maxEmptyBulkDelete | integer | 否 | max-empty-bulk-delete,单次缩容最大节点数 |
| newPodScaleUpDelay | integer | 否 | newPodScaleUpDelay，新pod建立多久之后才触发CA, 默认 0 |
| bufferResourceRatio | integer | 否 | buffer-resource-ratio,触发扩容资源阈值百分比，集群资源使用率超过该值，则触发扩容，默认 100 |
| okTotalUnreadyCount | integer | 否 | ok-total-unready-count,允许 unready 节点的数量 |
| maxNodeProvisionTime | integer | 否 | max-node-provision-time,等待节点提供最长时间，单位秒，默认 900 |
| scaleDownUnreadyTime | integer | 否 | scale-down-unready-time,unready节点缩容等待时间，单位秒 |
| scaleDownUnneededTime | integer | 否 | scale-down-unneeded-time,执行缩容等待时间，节点连续空闲多少分钟后被缩容，默认10分钟 |
| bufferResourceCpuRatio | integer | 否 | bufferResourceCpuRatio,触发扩容资源阈值百分比，集群cpu资源使用率超过该值，则触发扩容，默认 100 |
| bufferResourceMemRatio | integer | 否 | bufferResourceMemRatio,触发扩容资源阈值百分比，集群mem资源使用率超过该值，则触发扩容，默认 100 |
| scaleDownDelayAfterAdd | integer | 否 | scale-down-delay-after-add,扩容后判断缩容时间间隔，单位秒 |
| skipNodesWithSystemPods | boolean | 否 | 忽略kube-system NS下非DaemonSet管理的Pod的节点，默认false |
| maxGracefulTerminationSec | integer | 否 | max-graceful-termination-sec,缩容时，等待 Pod 退出最长时间 |
| maxTotalUnreadyPercentage | integer | 否 | max-total-unready-percentage,unready节点超过集群总节点的百分比，超过此阈值则停止自动扩容 |
| scaleDownDelayAfterDelete | integer | 否 | scale-down-delay-after-delete,连续两次缩容时间间隔，单位秒 |
| skipNodesWithLocalStorage | boolean | 否 | 忽略有本地存储的节点，默认为false |
| scaleDownDelayAfterFailure | integer | 否 | scale-down-delay-after-failure,缩容失败后重试时间间隔，单位秒 |
| ignoreDaemonSetsUtilization | boolean | 否 | 忽略DaemonSet的资源计算 |
| unregisteredNodeRemovalTime | integer | 否 | cluster-autoscaler等待多长时间将删除未在kubernetes中注册的节点，默认30分钟 |
| expendablePodsPriorityCutoff | integer | 否 | 优先级低于此值的 pod，pending 不会触发扩容，缩容时会直接 kill, 默认值-10 |
| scaleDownUtilizationThreahold | integer | 否 | scale-down-utilization-threshold,触发缩容资源阈值，节点资源使用量低于多少百分比判定为空闲，默认为50 |
| scaleDownGpuUtilizationThreshold | integer | 否 | scale-down-gpu-utilization-threshold,触发缩容资源阈值(GPU)，节点资源使用量低于多少百分比判定为空闲，默认为50 |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/autoscalingoption/{clusterID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "projectID": "",
  "updater": ""
}'
```
