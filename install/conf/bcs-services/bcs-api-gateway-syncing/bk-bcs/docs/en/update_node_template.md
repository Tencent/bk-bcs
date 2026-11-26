### Description

Update a project node template

Update node template information.

### Method and Path

`PUT /clustermanager/v1/projects/{projectID}/nodetemplates/{nodeTemplateID}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectID | path | string | Yes | Project ID |
| nodeTemplateID | path | string | Yes | Node template ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| desc | string | No | Node template description |
| name | string | No | Node template name |
| labels | map<string, string> | No |  |
| module | object | No | ModuleInfo: business module information, mainly used for node module transfer |
| module.scaleInBizID | string | No | CC business ID of the scaled-down nodes, defaults to the business ID of the cluster |
| module.scaleOutBizID | string | No | CC business ID of the scaled-up nodes, defaults to the business ID of the cluster |
| module.scaleInModuleID | string | No | CC module ID, the module that nodes scaled down by CA are transferred to |
| module.scaleOutModuleID | string | No | CC module ID, the module that nodes scaled up by CA are transferred to |
| module.scaleInModuleName | string | No | CC module name, the module that nodes scaled down by CA are transferred to |
| module.scaleOutModuleName | string | No | CC module name, the module that nodes scaled up by CA are transferred to |
| nodeOS | string | No | Node template OS |
| taints | object[] | No | Initial taints of new instances |
| taints[].key | string | No | Taint key |
| taints[].value | string | No | Taint value |
| taints[].effect | string | No | Taint effect (NoSchedule, PreferNoSchedule, NoExecute) |
| gpuArgs | object | No |  |
| gpuArgs.cuda | object | No |  |
| gpuArgs.cuda.name | string | No | Node template image information |
| gpuArgs.cuda.version | string | No | Node template image information |
| gpuArgs.cudnn | object | No |  |
| gpuArgs.cudnn.name | string | No | cuDNN name |
| gpuArgs.cudnn.devName | string | No | cuDNN Dev name |
| gpuArgs.cudnn.docName | string | No | cuDNN Doc name |
| gpuArgs.cudnn.version | string | No | cuDNN version |
| gpuArgs.driver | object | No |  |
| gpuArgs.driver.name | string | No | Node template image information |
| gpuArgs.driver.version | string | No | Node template image information |
| gpuArgs.migEnable | boolean | No | Whether to enable the MIG feature |
| gpuArgs.customDriver | object | No |  |
| gpuArgs.customDriver.address | string | No | Custom GPU driver download link |
| runtime | object | No |  |
| runtime.runtimeVersion | string | No | Runtime version |
| runtime.containerRuntime | string | No | Container runtime |
| updater | string | Yes | Updater |
| dataDisks | object[] | No | Data disk information; not purchased if there is no default setting. Mount information of multiple data disks: when creating nodes, make sure the CVM purchase parameters include the information for purchasing multiple data disks. This parameter is mainly for scenarios where machines are produced automatically with multiple data disks |
| dataDisks[].diskSize | string | No | Data disk size, starting from 10G, default 0; not purchased when 0 |
| dataDisks[].diskType | string | No | Data disk type: LOCAL_BASIC (default), LOCAL_SSD, CLOUD_BASE, CLOUD_SSD, CLOUD_PREMIUM (premium cloud disk) |
| dataDisks[].fileSystem | string | No | File system (ext3/ext4/xfs) |
| dataDisks[].mountTarget | string | No | Mount directory |
| dataDisks[].diskPartition | string | No | Mount device name or partition name, required only when adding existing nodes |
| dataDisks[].autoFormatAndMount | boolean | No | Whether to automatically format and mount the disk |
| extraArgs | map<string, string> | No |  |
| extraInfo | object | No |  |
| extraInfo.values | map<string, string> | No |  |
| imageInfo | object | No | ImageInfo: image information used to create CVM instances |
| imageInfo.imageID | string | No | Image ID, required |
| imageInfo.imageOs | string | No | Image OS |
| imageInfo.imageName | string | No | Image name |
| imageInfo.imageType | string | No | Image type (PUBLIC_IMAGE/PRIVATE_IMAGE/MARKET_IMAGE/BCS_IMAGE) |
| userScript | string | No | Base64-encoded user script, executed after the k8s components are running; the script must be reentrant and retryable. If the node should join scheduling only after initialization completes, use it together with the unschedulable parameter and add the command kubectl uncordon nodename --kubeconfig=/root/.kube/config at the end of userScript so the node joins scheduling |
| annotations | object | No |  |
| annotations.values | map<string, string> | No |  |
| mountTarget | string | No | Mount point of the node data disk; data disks are not mounted by default. Data disks already formatted with ext3, ext4, or xfs are mounted directly; data disks with other file systems or unformatted are automatically formatted as ext4 (xfs on tlinux) and mounted. This setting does not take effect for cloud servers with no data disk or multiple data disks. BCS default /data |
| unSchedulable | integer | No | Whether added nodes participate in scheduling. Default 0 means they participate; non-zero means they do not (can be overridden when adding nodes) |
| dockerGraphPath | string | No | Data directory when the node runtime is docker, BCS default /data/bcs/service/docker |
| ScaleInPreScript | string | No | Post-script for scaling down nodes: base64-encoded user script. |
| ScaleInPostScript | string | No | Post-script for scaling down nodes: base64-encoded user script. |
| preStartUserScript | string | No | Base64-encoded user script, executed before the node is initialized. Note: currently only takes effect when adding existing nodes |
| scaleInExtraAddons | object | No | Automation templates of each module, integrated with the Job system to perform custom operations. Template parameters for different operations on different clouds must be customized; most operations only need a pre-action or post-action. Freely extensible |
| scaleInExtraAddons.plugins | map<string, object> | No |  |
| scaleInExtraAddons.plugins.{key}.link | string | No | bksops template link, used to call Standard Operations (SOPS) tasks remotely |
| scaleInExtraAddons.plugins.{key}.params | map<string, string> | No |  |
| scaleInExtraAddons.plugins.{key}.system | string | No | Plugin system; this plugin is bksops |
| scaleInExtraAddons.plugins.{key}.allowSkipWhenFailed | boolean | No | allowSkipWhenFailed: whether the step can be skipped when the plugin fails, not allowed by default |
| scaleInExtraAddons.preActions | string[] | No | List of pre-action automation templates; the action is executed before the operation |
| scaleInExtraAddons.postActions | string[] | No | List of post-action automation templates; the action is executed after the operation |
| scaleOutExtraAddons | object | No | Automation templates of each module, integrated with the Job system to perform custom operations. Template parameters for different operations on different clouds must be customized; most operations only need a pre-action or post-action. Freely extensible |
| scaleOutExtraAddons.plugins | map<string, object> | No |  |
| scaleOutExtraAddons.plugins.{key}.link | string | No | bksops template link, used to call Standard Operations (SOPS) tasks remotely |
| scaleOutExtraAddons.plugins.{key}.params | map<string, string> | No |  |
| scaleOutExtraAddons.plugins.{key}.system | string | No | Plugin system; this plugin is bksops |
| scaleOutExtraAddons.plugins.{key}.allowSkipWhenFailed | boolean | No | allowSkipWhenFailed: whether the step can be skipped when the plugin fails, not allowed by default |
| scaleOutExtraAddons.preActions | string[] | No | List of pre-action automation templates; the action is executed before the operation |
| scaleOutExtraAddons.postActions | string[] | No | List of post-action automation templates; the action is executed after the operation |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/projects/{projectID}/nodetemplates/{nodeTemplateID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "updater": ""
}'
```
