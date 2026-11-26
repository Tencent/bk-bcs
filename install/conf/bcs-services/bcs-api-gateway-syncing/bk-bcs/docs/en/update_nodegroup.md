### Description

Update a NodeGroup

Update NodeGroup information.

### Method and Path

`PUT /clustermanager/v1/nodegroup/{nodeGroupID}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | Yes | Node pool ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| desc | string | No | Update the description of a node group |
| name | string | No | Node group name |
| tags | map<string, string> | No |  |
| labels | map<string, string> | No |  |
| nodeOS | string | No | OS of new instances; see the default value in the cloud configuration |
| region | string | No | Region associated with the node group |
| taints | map<string, string> | No |  |
| updater | string | No | Updater of the information |
| provider | string | No | Cloud implementation that the NodeGroup depends on, used for combining and extending implementations. Empty by default; if set, it must be a CloudID |
| bkCloudID | integer | No | Cloud area ID |
| clusterID | string | No | Cluster associated with the node group; this is a BCS cluster ID |
| extraInfo | map<string, string> | No |  |
| consumerID | string | No | consumerID, used to apply for resources from the resourceManager module |
| autoScaling | object | No |  |
| autoScaling.vpcID | string | No | VPC ID of the autoscaling group |
| autoScaling.zones | string[] | No | Preferred zone IDs for instances scaled up by the autoscaling group; multiple zones are prioritized in order, earlier ones first |
| autoScaling.maxSize | integer | No | Maximum number of instances in the autoscaling group |
| autoScaling.minSize | integer | No | Minimum number of instances in the scaling group |
| autoScaling.subnetIDs | string[] | No | Preferred subnet IDs for instances scaled up by the autoscaling group; multiple subnet IDs are prioritized in order, earlier ones first |
| autoScaling.timeRanges | object[] | No | Configuration for scheduled auto scale-up of cluster nodes |
| autoScaling.timeRanges[].name | string | No | Name of the scheduled scaling job |
| autoScaling.timeRanges[].zone | string | No | Time zone of the cron schedule; defaults to the time zone of the service if not specified |
| autoScaling.timeRanges[].schedule | string | No | Cron schedule |
| autoScaling.timeRanges[].desiredNum | integer | No | Desired number of nodes |
| autoScaling.autoUpgrade | boolean | No | Enable automatic GKE version upgrade; forcibly enabled if the cluster is on a release channel |
| autoScaling.desiredSize | integer | No | Desired number of instances for autoscaling |
| autoScaling.retryPolicy | string | No | Retry policy when instance creation fails: IMMEDIATE_RETRY (at most 5 times), INCREMENTAL_INTERVALS, NO_RETRY. Default IMMEDIATE_RETRY. During scale-up, combinations of subnet and zone are tried one by one until the maximum number of failures is reached or all combinations fail. |
| autoScaling.scalingMode | string | No | Scaling mode. CLASSIC_SCALING (default): create new instances on scale-up and destroy instances on scale-down; WAKE_UP_STOPPED_SCALING: shut down instances instead of destroying them on scale-down, and wake up stopped instances first on scale-up. |
| autoScaling.serviceRole | string | No | Name of the IAM role specified when creating an EKS node pool |
| autoScaling.autoScalingID | string | No | Autoscaling group ID, ignored when the information is created; the ID is a self-built ID or a cloud infrastructure ID |
| autoScaling.autoScalingName | string | No | Autoscaling group name |
| autoScaling.defaultCooldown | integer | No | Default scaling cooldown period of the autoscaling group, default 300 seconds |
| autoScaling.replaceUnhealthy | boolean | No | Enable the service that monitors and replaces unhealthy nodes, default false. A node is considered unhealthy if it cannot be pinged for 1 consecutive minute! |
| autoScaling.multiZoneSubnetPolicy | string | No | Valid values: PRIORITY, EQUALITY. PRIORITY: instances are created in higher-priority subnets and zones by default. EQUALITY: all zones and subnets have equal chances |
| nodeTemplate | object | No | Node template, mainly used to set common properties of Kubernetes cluster nodes |
| nodeTemplate.desc | string | No | Node template description |
| nodeTemplate.name | string | No | Node template name |
| nodeTemplate.image | object | No | ImageInfo: image information used to create CVM instances |
| nodeTemplate.image.imageID | string | No | Image ID, required |
| nodeTemplate.image.imageOs | string | No | Image OS |
| nodeTemplate.image.imageName | string | No | Image name |
| nodeTemplate.image.imageType | string | No | Image type (PUBLIC_IMAGE/PRIVATE_IMAGE/MARKET_IMAGE/BCS_IMAGE) |
| nodeTemplate.labels | map<string, string> | No |  |
| nodeTemplate.module | object | No | ModuleInfo: business module information, mainly used for node module transfer |
| nodeTemplate.module.scaleInBizID | string | No | CC business ID of the scaled-down nodes, defaults to the business ID of the cluster |
| nodeTemplate.module.scaleOutBizID | string | No | CC business ID of the scaled-up nodes, defaults to the business ID of the cluster |
| nodeTemplate.module.scaleInModuleID | string | No | CC module ID, the module that nodes scaled down by CA are transferred to |
| nodeTemplate.module.scaleOutModuleID | string | No | CC module ID, the module that nodes scaled up by CA are transferred to |
| nodeTemplate.module.scaleInModuleName | string | No | CC module name, the module that nodes scaled down by CA are transferred to |
| nodeTemplate.module.scaleOutModuleName | string | No | CC module name, the module that nodes scaled up by CA are transferred to |
| nodeTemplate.nodeOS | string | No | Node template OS |
| nodeTemplate.taints | object[] | No | Initial taints of new instances |
| nodeTemplate.taints[].key | string | No | Taint key |
| nodeTemplate.taints[].value | string | No | Taint value |
| nodeTemplate.taints[].effect | string | No | Taint effect (NoSchedule, PreferNoSchedule, NoExecute) |
| nodeTemplate.creator | string | No |  |
| nodeTemplate.gpuArgs | object | No |  |
| nodeTemplate.gpuArgs.cuda | object | No |  |
| nodeTemplate.gpuArgs.cuda.name | string | No | Node template image information |
| nodeTemplate.gpuArgs.cuda.version | string | No | Node template image information |
| nodeTemplate.gpuArgs.cudnn | object | No |  |
| nodeTemplate.gpuArgs.cudnn.name | string | No | cuDNN name |
| nodeTemplate.gpuArgs.cudnn.devName | string | No | cuDNN Dev name |
| nodeTemplate.gpuArgs.cudnn.docName | string | No | cuDNN Doc name |
| nodeTemplate.gpuArgs.cudnn.version | string | No | cuDNN version |
| nodeTemplate.gpuArgs.driver | object | No |  |
| nodeTemplate.gpuArgs.driver.name | string | No | Node template image information |
| nodeTemplate.gpuArgs.driver.version | string | No | Node template image information |
| nodeTemplate.gpuArgs.migEnable | boolean | No | Whether to enable the MIG feature |
| nodeTemplate.gpuArgs.customDriver | object | No |  |
| nodeTemplate.gpuArgs.customDriver.address | string | No | Custom GPU driver download link |
| nodeTemplate.runtime | object | No |  |
| nodeTemplate.runtime.runtimeVersion | string | No | Runtime version |
| nodeTemplate.runtime.containerRuntime | string | No | Container runtime |
| nodeTemplate.updater | string | No |  |
| nodeTemplate.dataDisks | object[] | No | Data disk information; not purchased if there is no default setting. Mount information of multiple data disks: when creating nodes, make sure the CVM purchase parameters include the information for purchasing multiple data disks. This parameter is mainly for scenarios where machines are produced automatically with multiple data disks |
| nodeTemplate.dataDisks[].diskSize | string | No | Data disk size, starting from 10G, default 0; not purchased when 0 |
| nodeTemplate.dataDisks[].diskType | string | No | Data disk type: LOCAL_BASIC (default), LOCAL_SSD, CLOUD_BASE, CLOUD_SSD, CLOUD_PREMIUM (premium cloud disk) |
| nodeTemplate.dataDisks[].fileSystem | string | No | File system (ext3/ext4/xfs) |
| nodeTemplate.dataDisks[].mountTarget | string | No | Mount directory |
| nodeTemplate.dataDisks[].diskPartition | string | No | Mount device name or partition name, required only when adding existing nodes |
| nodeTemplate.dataDisks[].autoFormatAndMount | boolean | No | Whether to automatically format and mount the disk |
| nodeTemplate.extraArgs | map<string, string> | No |  |
| nodeTemplate.extraInfo | map<string, string> | No |  |
| nodeTemplate.projectID | string | No | Unique BCS project identifier, a 32-character hexadecimal string (such as an MD5). Difference from projectCode: projectID is the internal API identifier, while projectCode is the human-readable project code. |
| nodeTemplate.createTime | string | No |  |
| nodeTemplate.updateTime | string | No |  |
| nodeTemplate.userScript | string | No | Post-script for scaling up nodes: base64-encoded user script. Executed after the k8s components are running; the script must be reentrant and retryable. If the node should join scheduling only after initialization completes, use it together with the unschedulable parameter and add the command kubectl uncordon nodename --kubeconfig=/root/.kube/config at the end of userScript so the node joins scheduling |
| nodeTemplate.annotations | map<string, string> | No |  |
| nodeTemplate.mountTarget | string | No | Mount point of the node data disk; data disks are not mounted by default. Data disks already formatted with ext3, ext4, or xfs are mounted directly; data disks with other file systems or unformatted are automatically formatted as ext4 (xfs on tlinux) and mounted. This setting does not take effect for cloud servers with no data disk or multiple data disks. BCS default /data |
| nodeTemplate.unSchedulable | integer | No | Whether added nodes participate in scheduling. Default 0 means they participate; non-zero means they do not (can be overridden when adding nodes) |
| nodeTemplate.maxPodsPerNode | integer | No | Maximum number of pods per node |
| nodeTemplate.nodeTemplateID | string | No | Node template ID |
| nodeTemplate.skipSystemInit | boolean | No | Whether to skip system initialization; executed by default |
| nodeTemplate.dockerGraphPath | string | No | Data directory when the node runtime is docker, BCS default /data/bcs/service/docker |
| nodeTemplate.bcsScaleInAddons | object | No | Automation templates of each module, integrated with the Job system to perform custom operations. Template parameters for different operations on different clouds must be customized; most operations only need a pre-action or post-action. Freely extensible |
| nodeTemplate.bcsScaleInAddons.plugins | map<string, object> | No |  |
| nodeTemplate.bcsScaleInAddons.plugins.{key}.link | string | No | bksops template link, used to call Standard Operations (SOPS) tasks remotely |
| nodeTemplate.bcsScaleInAddons.plugins.{key}.params | map<string, string> | No |  |
| nodeTemplate.bcsScaleInAddons.plugins.{key}.system | string | No | Plugin system; this plugin is bksops |
| nodeTemplate.bcsScaleInAddons.plugins.{key}.allowSkipWhenFailed | boolean | No | allowSkipWhenFailed: whether the step can be skipped when the plugin fails, not allowed by default |
| nodeTemplate.bcsScaleInAddons.preActions | string[] | No | List of pre-action automation templates; the action is executed before the operation |
| nodeTemplate.bcsScaleInAddons.postActions | string[] | No | List of post-action automation templates; the action is executed after the operation |
| nodeTemplate.scaleInPreScript | string | No | Pre-script for scaling down nodes: base64-encoded user script. |
| nodeTemplate.bcsScaleOutAddons | object | No | Automation templates of each module, integrated with the Job system to perform custom operations. Template parameters for different operations on different clouds must be customized; most operations only need a pre-action or post-action. Freely extensible |
| nodeTemplate.bcsScaleOutAddons.plugins | map<string, object> | No |  |
| nodeTemplate.bcsScaleOutAddons.plugins.{key}.link | string | No | bksops template link, used to call Standard Operations (SOPS) tasks remotely |
| nodeTemplate.bcsScaleOutAddons.plugins.{key}.params | map<string, string> | No |  |
| nodeTemplate.bcsScaleOutAddons.plugins.{key}.system | string | No | Plugin system; this plugin is bksops |
| nodeTemplate.bcsScaleOutAddons.plugins.{key}.allowSkipWhenFailed | boolean | No | allowSkipWhenFailed: whether the step can be skipped when the plugin fails, not allowed by default |
| nodeTemplate.bcsScaleOutAddons.preActions | string[] | No | List of pre-action automation templates; the action is executed before the operation |
| nodeTemplate.bcsScaleOutAddons.postActions | string[] | No | List of post-action automation templates; the action is executed after the operation |
| nodeTemplate.scaleInPostScript | string | No | Post-script for scaling down nodes: base64-encoded user script. |
| nodeTemplate.preStartUserScript | string | No | Pre-script for scaling up nodes: base64-encoded user script. Executed before the node is initialized. Note: currently only takes effect when adding existing nodes |
| nodeTemplate.scaleInExtraAddons | object | No | Automation templates of each module, integrated with the Job system to perform custom operations. Template parameters for different operations on different clouds must be customized; most operations only need a pre-action or post-action. Freely extensible |
| nodeTemplate.scaleInExtraAddons.plugins | map<string, object> | No |  |
| nodeTemplate.scaleInExtraAddons.plugins.{key}.link | string | No | bksops template link, used to call Standard Operations (SOPS) tasks remotely |
| nodeTemplate.scaleInExtraAddons.plugins.{key}.params | map<string, string> | No |  |
| nodeTemplate.scaleInExtraAddons.plugins.{key}.system | string | No | Plugin system; this plugin is bksops |
| nodeTemplate.scaleInExtraAddons.plugins.{key}.allowSkipWhenFailed | boolean | No | allowSkipWhenFailed: whether the step can be skipped when the plugin fails, not allowed by default |
| nodeTemplate.scaleInExtraAddons.preActions | string[] | No | List of pre-action automation templates; the action is executed before the operation |
| nodeTemplate.scaleInExtraAddons.postActions | string[] | No | List of post-action automation templates; the action is executed after the operation |
| nodeTemplate.scaleOutExtraAddons | object | No | Automation templates of each module, integrated with the Job system to perform custom operations. Template parameters for different operations on different clouds must be customized; most operations only need a pre-action or post-action. Freely extensible |
| nodeTemplate.scaleOutExtraAddons.plugins | map<string, object> | No |  |
| nodeTemplate.scaleOutExtraAddons.plugins.{key}.link | string | No | bksops template link, used to call Standard Operations (SOPS) tasks remotely |
| nodeTemplate.scaleOutExtraAddons.plugins.{key}.params | map<string, string> | No |  |
| nodeTemplate.scaleOutExtraAddons.plugins.{key}.system | string | No | Plugin system; this plugin is bksops |
| nodeTemplate.scaleOutExtraAddons.plugins.{key}.allowSkipWhenFailed | boolean | No | allowSkipWhenFailed: whether the step can be skipped when the plugin fails, not allowed by default |
| nodeTemplate.scaleOutExtraAddons.preActions | string[] | No | List of pre-action automation templates; the action is executed before the operation |
| nodeTemplate.scaleOutExtraAddons.postActions | string[] | No | List of post-action automation templates; the action is executed after the operation |
| nodeTemplate.allowSkipScaleInWhenFailed | boolean | No | Whether the flow can be skipped when scale-down fails, not allowed by default |
| nodeTemplate.allowSkipScaleOutWhenFailed | boolean | No | Whether the flow can be skipped when scale-up fails, not allowed by default |
| cloudAreaName | string | No | Cloud area name |
| launchTemplate | object | No |  |
| launchTemplate.CPU | integer | No | CPU of the instance type; mutually exclusive with instanceType and takes higher priority |
| launchTemplate.GPU | integer | No | GPU of the instance type; mutually exclusive with instanceType and takes higher priority; may be 0 |
| launchTemplate.Mem | integer | No | Memory of the instance type; mutually exclusive with instanceType and takes higher priority |
| launchTemplate.charge | object | No |  |
| launchTemplate.charge.period | integer | No | Purchase period of the instance, in months. Valid values: 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 24, 36, 48, 60. |
| launchTemplate.charge.renewFlag | string | No | Auto-renewal flag. Valid values: NOTIFY_AND_AUTO_RENEW: notify on expiration and renew automatically; NOTIFY_AND_MANUAL_RENEW: notify on expiration without automatic renewal; DISABLE_NOTIFY_AND_MANUAL_RENEW: no notification and no automatic renewal. Default: NOTIFY_AND_MANUAL_RENEW. If set to NOTIFY_AND_AUTO_RENEW, the instance is renewed monthly after it expires as long as the account balance is sufficient. |
| launchTemplate.keyPair | object | No |  |
| launchTemplate.keyPair.keyID | string | No | Secret ID, required |
| launchTemplate.keyPair.keyPublic | string | No | Public key information (stored in base64) |
| launchTemplate.keyPair.keySecret | string | No | Private key information (stored in base64) |
| launchTemplate.selector | map<string, string> | No |  |
| launchTemplate.userData | string | No | Base64-encoded custom data, no longer than 16 KB. |
| launchTemplate.dataDisks | object[] | No | Data disk information; not purchased if there is no default setting |
| launchTemplate.dataDisks[].diskSize | string | No | Data disk size, starting from 10G, default 0; not purchased when 0 |
| launchTemplate.dataDisks[].diskType | string | No | Data disk type: LOCAL_BASIC (default), LOCAL_SSD, CLOUD_BASE, CLOUD_SSD, CLOUD_PREMIUM (premium cloud disk) |
| launchTemplate.imageInfo | object | No | ImageInfo: image information used to create CVM instances |
| launchTemplate.imageInfo.imageID | string | No | Image ID, required |
| launchTemplate.imageInfo.imageOs | string | No | Image OS |
| launchTemplate.imageInfo.imageName | string | No | Image name |
| launchTemplate.imageInfo.imageType | string | No | Image type (PUBLIC_IMAGE/PRIVATE_IMAGE/MARKET_IMAGE/BCS_IMAGE) |
| launchTemplate.projectID | string | No | Project identifier (in this configuration it may refer to a BlueKing project and so on; for non-BCS projects, the meaning depends on the actual business). In BCS it is a 32-character hexadecimal string. Difference from projectCode: projectID is the internal identifier, while projectCode is the human-readable project code. |
| launchTemplate.networkTag | string[] | No | Network tags, representing the firewall rules applied to each node |
| launchTemplate.systemDisk | object | No | DataDisk: data disk definition |
| launchTemplate.systemDisk.diskSize | string | No | Data disk size, starting from 10G, default 0; not purchased when 0 |
| launchTemplate.systemDisk.diskType | string | No | Data disk type: LOCAL_BASIC (default), LOCAL_SSD, CLOUD_BASE, CLOUD_SSD, CLOUD_PREMIUM (premium cloud disk) |
| launchTemplate.instanceType | string | No | Instance type string; not required if CPU and memory are configured, in which case the nearest larger instance type is matched by default |
| launchTemplate.internetAccess | object | No | InternetAccessible: public network bandwidth settings |
| launchTemplate.internetAccess.publicIP | string | No | Public IP address |
| launchTemplate.internetAccess.publicIPAssigned | boolean | No | Whether to assign a public IP. Default false. |
| launchTemplate.internetAccess.publicAccessCidrs | string[] | No | Public IP CIDRs allowed to access the Kubernetes API server |
| launchTemplate.internetAccess.bandwidthPackageId | string | No | Shared bandwidth package ID |
| launchTemplate.internetAccess.internetChargeType | string | No | Network billing type. BANDWIDTH_PREPAID: prepaid by bandwidth; TRAFFIC_POSTPAID_BY_HOUR: pay-as-you-go by traffic per hour; BANDWIDTH_POSTPAID_BY_HOUR: pay-as-you-go by bandwidth per hour; BANDWIDTH_PACKAGE: bandwidth package users |
| launchTemplate.internetAccess.internetMaxBandwidth | string | No | Upper limit of public outbound bandwidth, in Mbps. Default: 0 Mbps. |
| launchTemplate.internetAccess.nodePublicIPPrefixID | string | No | Public IP prefix ID of the node |
| launchTemplate.isMonitorService | boolean | No | Whether to enable cloud monitoring when new instances start, optional, enabled by default |
| launchTemplate.securityGroupIDs | string[] | No | List of security group IDs associated with new instances; if not specified, BCS uses the information reserved in each cloud configuration |
| launchTemplate.initLoginPassword | string | No | Initial password of new instances |
| launchTemplate.initLoginUsername | string | No | Initial username of new instances |
| launchTemplate.isSecurityService | boolean | No | Whether to enable cloud security when new instances start, optional; disabled by default for yunti |
| launchTemplate.instanceChargeType | string | No | Billing mode of the instance type: POSTPAID_BY_HOUR (pay-as-you-go by hour), SPOTPAID (spot), PREPAID (monthly/yearly subscription). If not set, BCS currently uses monthly/yearly subscription by default |
| launchTemplate.launchConfigureName | string | No | Configuration template name |
| launchTemplate.launchConfigurationID | string | No | Node configuration template ID, a self-built ID or a cloud ID |
| onlyUpdateInfo | boolean | No | onlyUpdateInfo: only update the data without running the flow |
| enableAutoscale | boolean | No | Whether to enable autoscaling, default false |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/nodegroup/{nodeGroupID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "desc": "",
  "name": "",
  "tags": {},
  "labels": {},
  "nodeOS": "",
  "region": "",
  "taints": {},
  "updater": "",
  "provider": "",
  "bkCloudID": 0,
  "clusterID": "",
  "extraInfo": {},
  "consumerID": "",
  "autoScaling": {},
  "nodeTemplate": {},
  "cloudAreaName": "",
  "launchTemplate": {},
  "onlyUpdateInfo": false,
  "enableAutoscale": false
}'
```
