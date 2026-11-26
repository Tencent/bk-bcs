### Description

Update a cluster

Update cluster information. This API only updates information and does not trigger any automated cluster management actions.

### Method and Path

`PUT /clustermanager/v1/cluster/{clusterID}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| clusterID | path | string | Yes | Cluster ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| vpcID | string | No | VPC ID of the cluster, required for cloud clusters |
| labels | map<string, string> | No |  |
| master | string[] | No | List of cluster master IPs |
| region | string | No | Region of the cluster |
| status | string | No | Cluster status, possible values CREATING, RUNNING, DELETING, FALURE, INITIALIZATION, DELETED |
| creator | string | No | Creator name |
| isMixed | boolean | No | Whether the cluster is a co-located (mixed deployment) cluster |
| labels2 | object | No |  |
| labels2.values | map<string, string> | No |  |
| updater | string | No | Operator name |
| moduleID | string | No | Cluster module ID (module transfer when CA adds nodes) |
| provider | string | No | Cluster provider, cloud template ID, which affects the cloud infrastructure management flow |
| systemID | string | No | Resource ID of the Kubernetes cluster on each cloud platform |
| ExtraInfo | map<string, string> | No |  |
| bcsAddons | map<string, object> | No |  |
| bcsAddons.{key}.link | string | No | bksops template link, used to call Standard Operations (SOPS) tasks remotely |
| bcsAddons.{key}.params | map<string, string> | No |  |
| bcsAddons.{key}.system | string | No | Plugin system; this plugin is bksops |
| bcsAddons.{key}.allowSkipWhenFailed | boolean | No | allowSkipWhenFailed: whether the step can be skipped when the plugin fails, not allowed by default |
| is_shared | boolean | No | Whether it is a shared cluster, default false |
| projectID | string | No | Unique BCS project identifier, a 32-character hexadecimal string (such as an MD5). Difference from projectCode: projectID is the internal API identifier, while projectCode is the human-readable project code. |
| businessID | string | No | CMDB business ID |
| createTime | string | No | Update the cluster creation time, in the format time.Now().Format(time.RFC3339) |
| engineType | string | No | Engine type, [k8s, mesos], default k8s |
| manageType | string | No | Cluster management type, applies to public clouds: MANAGED_CLUSTER (managed cluster on the cloud), INDEPENDENT_CLUSTER (standalone cluster maintained by yourself) |
| clusterName | string | No | Cluster name |
| clusterType | string | No | Cluster type, such as [federation, single]; federation means a federated cluster and single means a standalone cluster, default single |
| description | string | No | Brief description of the cluster |
| environment | string | No | Cluster environment, such as [prod, debug, stag] |
| extraAddons | map<string, object> | No |  |
| extraAddons.{key}.link | string | No | bksops template link, used to call Standard Operations (SOPS) tasks remotely |
| extraAddons.{key}.params | map<string, string> | No |  |
| extraAddons.{key}.system | string | No | Plugin system; this plugin is bksops |
| extraAddons.{key}.allowSkipWhenFailed | boolean | No | allowSkipWhenFailed: whether the step can be skipped when the plugin fails, not allowed by default |
| isExclusive | boolean | No | Whether the cluster is exclusive to the business |
| networkType | string | No | Cluster network type (underlay/overlay) |
| nodeSettings | object | No | Common configuration of cluster nodes |
| nodeSettings.labels | map<string, string> | No |  |
| nodeSettings.taints | object[] | No | Initial taints of new instances |
| nodeSettings.taints[].key | string | No | Taint key |
| nodeSettings.taints[].value | string | No | Taint value |
| nodeSettings.taints[].effect | string | No | Taint effect (NoSchedule, PreferNoSchedule, NoExecute) |
| nodeSettings.extraArgs | map<string, string> | No |  |
| nodeSettings.masterLogin | object | No |  |
| nodeSettings.masterLogin.keyPair | object | No |  |
| nodeSettings.masterLogin.keyPair.keyID | string | No | Secret ID, required |
| nodeSettings.masterLogin.keyPair.keyPublic | string | No | Public key information (stored in base64) |
| nodeSettings.masterLogin.keyPair.keySecret | string | No | Private key information (stored in base64) |
| nodeSettings.masterLogin.initLoginPassword | string | No | Initial password of new instances; generated automatically if not set |
| nodeSettings.masterLogin.initLoginUsername | string | No | Initial username of new instances |
| nodeSettings.mountTarget | string | No | Mount point of the node directory disk, BCS default /data |
| nodeSettings.workerLogin | object | No |  |
| nodeSettings.workerLogin.keyPair | object | No |  |
| nodeSettings.workerLogin.keyPair.keyID | string | No | Secret ID, required |
| nodeSettings.workerLogin.keyPair.keyPublic | string | No | Public key information (stored in base64) |
| nodeSettings.workerLogin.keyPair.keySecret | string | No | Private key information (stored in base64) |
| nodeSettings.workerLogin.initLoginPassword | string | No | Initial password of new instances; generated automatically if not set |
| nodeSettings.workerLogin.initLoginUsername | string | No | Initial username of new instances |
| nodeSettings.unSchedulable | integer | No | Whether added nodes participate in scheduling. Default 0 means they participate; non-zero means they do not (can be overridden when adding nodes) |
| nodeSettings.dockerGraphPath | string | No | Data directory when the node runtime is docker, BCS default /data/bcs/service/docker |
| nodeSettings.masterSecurityGroups | string[] | No | Security group settings of master nodes |
| nodeSettings.workerSecurityGroups | string[] | No | Security group settings of worker nodes |
| sharedRanges | object | No |  |
| sharedRanges.bizs | string[] | No |  |
| sharedRanges.projectIdOrCodes | string[] | No |  |
| cloudAccountID | string | No | Cloud account ID associated with the cluster, empty by default. Mainly used to obtain cloud account credentials. Cloud accounts are managed centrally in private cloud scenarios, while credentials of different cloud accounts are managed in public cloud scenarios |
| extraClusterID | string | No | Additional cluster ID of the imported cluster, empty by default |
| importCategory | string | No | When clusterCategory is importer, used to indicate whether the cluster was imported via kubeConfig or cloud, empty by default |
| clusterCategory | string | No | Cluster category, mainly used to indicate whether the cluster is self-built or imported (builder/importer), self-built by default |
| isCommonCluster | boolean | No | Whether it is a public cluster, default false |
| networkSettings | object | No |  |
| networkSettings.status | string | No | Cluster network status, mainly records the network status while network components are being changed |
| networkSettings.cidrStep | integer | No | CIDR step for automatic allocation (default 4096 in production and 2048 in other environments) |
| networkSettings.networkMode | string | No | VpcCni network mode of the cluster (currently supports shared ENI mode tke-route-eni and exclusive ENI mode tke-direct-eni; shared ENI mode by default) |
| networkSettings.enableVPCCni | boolean | No | enableVPCCni: whether to enable VPC-CNI network mode (when enabled, the add flow is enabled) |
| networkSettings.eniSubnetIDs | string[] | No | Subnet ID of ENIs in VPC-CNI network mode |
| networkSettings.subnetSource | object | No |  |
| networkSettings.subnetSource.new | object[] | No | Subnets to apply for in VPC-CNI network mode |
| networkSettings.subnetSource.new[].mask | integer | No | Netmask size when applying for VPC-CNI subnets |
| networkSettings.subnetSource.new[].zone | string | No | Zone in the region when applying for VPC-CNI subnets |
| networkSettings.subnetSource.new[].ipCnt | integer | No | Number of IPs when applying for VPC-CNI subnets |
| networkSettings.subnetSource.existed | object | No |  |
| networkSettings.subnetSource.existed.ids | string[] | No | Use existing subnet IDs directly |
| networkSettings.clusterIpType | string | No | Network type used by the cluster (ipv4/ipv6/dual), currently ipv4 by default |
| networkSettings.maxNodePodNum | integer | No | Maximum number of pods on a node |
| networkSettings.maxServiceNum | integer | No | Maximum number of services in the cluster |
| networkSettings.isStaticIpMode | boolean | No | Whether VPC-CNI mode of the cluster uses non-fixed IPs, default FALSE (non-fixed IP) |
| networkSettings.clusterIPv4CIDR | string | No | Total IPv4 address pool of the cluster |
| networkSettings.clusterIPv6CIDR | string | No | Total IPv6 address pool of the cluster |
| networkSettings.serviceIPv4CIDR | string | No | IPv4 address pool used by cluster services |
| networkSettings.serviceIPv6CIDR | string | No | IPv6 address pool used by cluster services |
| networkSettings.multiClusterCIDR | string[] | No | Extended CIDR of the cluster, configured differently for different clouds |
| networkSettings.claimExpiredSeconds | integer | No | Recycle time of ENI IPs in VPC-CNI network mode |
| federationClusterID | string | No | If this cluster is part of a federated cluster, this ID records the federation host information |
| clusterBasicSettings | object | No |  |
| clusterBasicSettings.OS | string | No | OS used by the cluster (image ID/public image; the default image ID is used when empty) |
| clusterBasicSettings.area | object | No |  |
| clusterBasicSettings.area.bkCloudID | integer | No | Cloud area ID |
| clusterBasicSettings.area.bkCloudName | string | No | Cloud area name |
| clusterBasicSettings.module | object | No |  |
| clusterBasicSettings.module.masterModuleID | string | No | CC module ID, the module that master nodes are transferred to |
| clusterBasicSettings.module.workerModuleID | string | No | CC module ID, the module that worker nodes are transferred to |
| clusterBasicSettings.module.masterModuleName | string | No | CC module name, the module that master nodes are transferred to |
| clusterBasicSettings.module.workerModuleName | string | No | CC module name, the module that worker nodes are transferred to |
| clusterBasicSettings.version | string | No | Kubernetes version in use |
| clusterBasicSettings.subnetID | string | No | When the Cilium Overlay network plugin is selected, TKE takes 2 IPs from this subnet to create an internal load balancer |
| clusterBasicSettings.clusterTags | map<string, string> | No |  |
| clusterBasicSettings.versionName | string | No | Name of the Kubernetes version in use |
| clusterBasicSettings.clusterLevel | string | No | Cluster level, applies to managed clusters |
| clusterBasicSettings.upgradePolicy | object | No |  |
| clusterBasicSettings.upgradePolicy.supportType | string | No | AWS EKS upgrade policy type (EXTENDED\|STANDARD) |
| clusterBasicSettings.isAutoUpgradeClusterLevel | boolean | No | Whether to enable automatic cluster level adjustment, applies to managed clusters |
| clusterAdvanceSettings | object | No |  |
| clusterAdvanceSettings.IPVS | boolean | No | IPVS feature of the Kubernetes cluster, default false |
| clusterAdvanceSettings.enableHa | boolean | No | Whether high availability is enabled for the self-built cluster |
| clusterAdvanceSettings.extraArgs | map<string, string> | No |  |
| clusterAdvanceSettings.networkType | string | No | Cluster network type (GR (global routing) and VPC-CNI modes, default GR; CiliumOverlay mode is also supported (flannel, calico, or self-developed cloud network plugins)) |
| clusterAdvanceSettings.auditEnabled | boolean | No | Whether to enable auditing |
| clusterAdvanceSettings.runtimeVersion | string | No | Container runtime version |
| clusterAdvanceSettings.containerRuntime | string | No | Container runtime of the cluster, Docker or Containerd |
| clusterAdvanceSettings.deletionProtection | boolean | No | Whether to enable cluster deletion protection |
| clusterAdvanceSettings.clusterConnectSetting | object | No | ClusterConnectSetting: internal and external access information of the API server |
| clusterAdvanceSettings.clusterConnectSetting.domain | string | No | Access endpoint domain name set by the user |
| clusterAdvanceSettings.clusterConnectSetting.internet | object | No | InternetAccessible: public network bandwidth settings |
| clusterAdvanceSettings.clusterConnectSetting.internet.publicIP | string | No | Public IP address |
| clusterAdvanceSettings.clusterConnectSetting.internet.publicIPAssigned | boolean | No | Whether to assign a public IP. Default false. |
| clusterAdvanceSettings.clusterConnectSetting.internet.publicAccessCidrs | string[] | No | Public IP CIDRs allowed to access the Kubernetes API server |
| clusterAdvanceSettings.clusterConnectSetting.internet.bandwidthPackageId | string | No | Shared bandwidth package ID |
| clusterAdvanceSettings.clusterConnectSetting.internet.internetChargeType | string | No | Network billing type. BANDWIDTH_PREPAID: prepaid by bandwidth; TRAFFIC_POSTPAID_BY_HOUR: pay-as-you-go by traffic per hour; BANDWIDTH_POSTPAID_BY_HOUR: pay-as-you-go by bandwidth per hour; BANDWIDTH_PACKAGE: bandwidth package users |
| clusterAdvanceSettings.clusterConnectSetting.internet.internetMaxBandwidth | string | No | Upper limit of public outbound bandwidth, in Mbps. Default: 0 Mbps. |
| clusterAdvanceSettings.clusterConnectSetting.internet.nodePublicIPPrefixID | string | No | Public IP prefix ID of the node |
| clusterAdvanceSettings.clusterConnectSetting.subnetId | string | No | Subnet ID of the cluster endpoint (required for internal network access) |
| clusterAdvanceSettings.clusterConnectSetting.isExtranet | boolean | No | isExtranet: cluster access over the external or internal network (true for external, false for internal, default false) |
| clusterAdvanceSettings.clusterConnectSetting.securityGroup | string | No | Security group to use; only required for external network access (required when external access is enabled) |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cluster/{clusterID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "vpcID": "",
  "labels": {},
  "master": [
    ""
  ],
  "region": "",
  "status": "",
  "creator": "",
  "isMixed": false,
  "labels2": {},
  "updater": "",
  "moduleID": "",
  "provider": "",
  "systemID": "",
  "ExtraInfo": {},
  "bcsAddons": {},
  "is_shared": false,
  "projectID": "",
  "businessID": "",
  "createTime": "",
  "engineType": "",
  "manageType": "",
  "clusterName": "",
  "clusterType": "",
  "description": "",
  "environment": "",
  "extraAddons": {},
  "isExclusive": false,
  "networkType": "",
  "nodeSettings": {},
  "sharedRanges": {},
  "cloudAccountID": "",
  "extraClusterID": "",
  "importCategory": "",
  "clusterCategory": "",
  "isCommonCluster": false,
  "networkSettings": {},
  "federationClusterID": "",
  "clusterBasicSettings": {},
  "clusterAdvanceSettings": {}
}'
```
