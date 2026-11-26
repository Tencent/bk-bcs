### 描述

更新Cluster

更新Cluster信息，该接口仅用于更新信息，不会触发任何集群管理的自动化动作。。

### 请求方法与路径

`PUT /clustermanager/v1/cluster/{clusterID}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| clusterID | path | string | 是 | 集群 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| vpcID | string | 否 | 集群私有网络id，云上集群填写 |
| labels | map<string, string> | 否 |  |
| master | string[] | 否 | 集群master IP列表 |
| region | string | 否 | 集群所在地域 |
| status | string | 否 | 集群状态，可能状态CREATING，RUNNING，DELETING，FALURE，INITIALIZATION，DELETED |
| creator | string | 否 | 创建人员名称 |
| isMixed | boolean | 否 | 标记该集群是否是混部集群 |
| labels2 | object | 否 |  |
| labels2.values | map<string, string> | 否 |  |
| updater | string | 否 | 操作人员名称 |
| moduleID | string | 否 | 集群模块ID(CA添加节点时模块转移) |
| provider | string | 否 | 集群提供者，云模板ID，影响具体云设施管理流程 |
| systemID | string | 否 | kubernetes集群在各云平台上资源ID |
| ExtraInfo | map<string, string> | 否 |  |
| bcsAddons | map<string, object> | 否 |  |
| bcsAddons.{key}.link | string | 否 | bksops模板链接，用于发起标准运维事务远程调用 |
| bcsAddons.{key}.params | map<string, string> | 否 |  |
| bcsAddons.{key}.system | string | 否 | 插件系统，本插件为bksops |
| bcsAddons.{key}.allowSkipWhenFailed | boolean | 否 | allowSkipWhenFailed插件执行失败时是否允许跳过, 默认不允许跳过 |
| is_shared | boolean | 否 | 是否为共享集群,默认false |
| projectID | string | 否 | BCS 项目唯一标识，32 位十六进制字符串（如 MD5）。与 projectCode 区别：projectID 为 API 内部标识，projectCode 为人类可读的项目英文编码。 |
| businessID | string | 否 | CMDB业务ID |
| createTime | string | 否 | 更新集群创建时间,格式为(time.Now().Format(time.RFC3339)) |
| engineType | string | 否 | 引擎类型，[k8s, mesos]，默认k8s |
| manageType | string | 否 | 集群管理类型，公有云时生效，MANAGED_CLUSTER(云上托管集群)，INDEPENDENT_CLUSTER(独立集群，自行维护) |
| clusterName | string | 否 | 集群名称 |
| clusterType | string | 否 | 集群类型, 例如[federation, single], federation表示为联邦集群，single表示独立集群，默认为single |
| description | string | 否 | 集群简要描述 |
| environment | string | 否 | 集群环境, 例如[prod, debug, stag] |
| extraAddons | map<string, object> | 否 |  |
| extraAddons.{key}.link | string | 否 | bksops模板链接，用于发起标准运维事务远程调用 |
| extraAddons.{key}.params | map<string, string> | 否 |  |
| extraAddons.{key}.system | string | 否 | 插件系统，本插件为bksops |
| extraAddons.{key}.allowSkipWhenFailed | boolean | 否 | allowSkipWhenFailed插件执行失败时是否允许跳过, 默认不允许跳过 |
| isExclusive | boolean | 否 | 是否为业务独占集群 |
| networkType | string | 否 | 集群网络类型(underlay/overlay) |
| nodeSettings | object | 否 | 集群节点通用配置 |
| nodeSettings.labels | map<string, string> | 否 |  |
| nodeSettings.taints | object[] | 否 | 新实例初始化taints信息 |
| nodeSettings.taints[].key | string | 否 | 污点 Key |
| nodeSettings.taints[].value | string | 否 | 污点 Value |
| nodeSettings.taints[].effect | string | 否 | 污点效果，(NoSchedule, PreferNoSchedule, NoExecute) |
| nodeSettings.extraArgs | map<string, string> | 否 |  |
| nodeSettings.masterLogin | object | 否 |  |
| nodeSettings.masterLogin.keyPair | object | 否 |  |
| nodeSettings.masterLogin.keyPair.keyID | string | 否 | 密钥ID，必填字段 |
| nodeSettings.masterLogin.keyPair.keyPublic | string | 否 | key公钥信息(base64存储) |
| nodeSettings.masterLogin.keyPair.keySecret | string | 否 | key私钥信息(base64存储) |
| nodeSettings.masterLogin.initLoginPassword | string | 否 | 新实例初始设置password,如果不设置系统自动生成 |
| nodeSettings.masterLogin.initLoginUsername | string | 否 | 新实例初始设置username |
| nodeSettings.mountTarget | string | 否 | 节点目录盘挂载点，BCS默认/data |
| nodeSettings.workerLogin | object | 否 |  |
| nodeSettings.workerLogin.keyPair | object | 否 |  |
| nodeSettings.workerLogin.keyPair.keyID | string | 否 | 密钥ID，必填字段 |
| nodeSettings.workerLogin.keyPair.keyPublic | string | 否 | key公钥信息(base64存储) |
| nodeSettings.workerLogin.keyPair.keySecret | string | 否 | key私钥信息(base64存储) |
| nodeSettings.workerLogin.initLoginPassword | string | 否 | 新实例初始设置password,如果不设置系统自动生成 |
| nodeSettings.workerLogin.initLoginUsername | string | 否 | 新实例初始设置username |
| nodeSettings.unSchedulable | integer | 否 | 设置加入的节点是否参与调度，默认值0表示参与调度，非0表示不参与调度(加入节点时可覆盖参数) |
| nodeSettings.dockerGraphPath | string | 否 | 节点运行时为docker时设置信息数据目录，BCS默认设置/data/bcs/service/docker |
| nodeSettings.masterSecurityGroups | string[] | 否 | master节点安全组设置 |
| nodeSettings.workerSecurityGroups | string[] | 否 | worker节点安全组设置 |
| sharedRanges | object | 否 |  |
| sharedRanges.bizs | string[] | 否 |  |
| sharedRanges.projectIdOrCodes | string[] | 否 |  |
| cloudAccountID | string | 否 | 集群关联的云账号ID,默认为空。主要功能是获取云账号凭证。私有云场景下统一管理cloud账号，而公有云场景纳管不同云账号凭证 |
| extraClusterID | string | 否 | 导入集群的额外集群ID标识信息,默认时空值 |
| importCategory | string | 否 | 当clusterCategory参数为importer时, 主要用于区分该集群是kubeConfig/cloud导入,默认为空 |
| clusterCategory | string | 否 | 集群类别，主要用于区分该集群是否是自建、导入(builder/importer), 默认是自建 |
| isCommonCluster | boolean | 否 | 是否为公共集群,默认false |
| networkSettings | object | 否 |  |
| networkSettings.status | string | 否 | 集群网络状态, 主要是变更网络组件过程中记录网络状态 |
| networkSettings.cidrStep | integer | 否 | 自动分配cidr步长设置(默认是生产环境4096、其他环境2048) |
| networkSettings.networkMode | string | 否 | 集群VpcCni网络模式(目前支持共享网卡模式tke-route-eni和独占网卡模式tke-direct-eni, 默认情况下是共享网卡模式) |
| networkSettings.enableVPCCni | boolean | 否 | enableVPCCni是否开启VPC-CNI网络模式(使能vpc-cni模式时,新增流程开启) |
| networkSettings.eniSubnetIDs | string[] | 否 | VPC-CNI网络模式下,弹性网卡的子网ID |
| networkSettings.subnetSource | object | 否 |  |
| networkSettings.subnetSource.new | object[] | 否 | VPC-CNI网络模式下申请subnet |
| networkSettings.subnetSource.new[].mask | integer | 否 | 申请vpc-cni网络subnet时的网络掩码大小 |
| networkSettings.subnetSource.new[].zone | string | 否 | 申请vpc-cni网络subnet时region下的可用区 |
| networkSettings.subnetSource.new[].ipCnt | integer | 否 | 申请vpc-cni网络subnet时的IP个数 |
| networkSettings.subnetSource.existed | object | 否 |  |
| networkSettings.subnetSource.existed.ids | string[] | 否 | 直接使用已存在子网IDs |
| networkSettings.clusterIpType | string | 否 | 集群使用的网络类型(ipv4/ipv6/dual),目前默认是ipv4类型 |
| networkSettings.maxNodePodNum | integer | 否 | 节点上最大Pod数量 |
| networkSettings.maxServiceNum | integer | 否 | 集群最大的Service数量 |
| networkSettings.isStaticIpMode | boolean | 否 | 集群VPC-CNI模式是否为非固定IP，默认: FALSE 非固定IP |
| networkSettings.clusterIPv4CIDR | string | 否 | 集群总IPv4地址池 |
| networkSettings.clusterIPv6CIDR | string | 否 | 集群总IPv6地址池 |
| networkSettings.serviceIPv4CIDR | string | 否 | 集群service使用的IPv4地址池 |
| networkSettings.serviceIPv6CIDR | string | 否 | 集群service使用的IPv6地址池 |
| networkSettings.multiClusterCIDR | string[] | 否 | 集群扩展CIDR,不同cloud配置不同 |
| networkSettings.claimExpiredSeconds | integer | 否 | VPC-CNI网络模式下,弹性网卡IP回收时间 |
| federationClusterID | string | 否 | 如果该集群为联邦集群的一部分，用该ID记录联邦Host信息 |
| clusterBasicSettings | object | 否 |  |
| clusterBasicSettings.OS | string | 否 | 集群使用OS信息(镜像ID/公共镜像, 为空时使用默认镜像ID) |
| clusterBasicSettings.area | object | 否 |  |
| clusterBasicSettings.area.bkCloudID | integer | 否 | 云区域 ID |
| clusterBasicSettings.area.bkCloudName | string | 否 | 云区域名称 |
| clusterBasicSettings.module | object | 否 |  |
| clusterBasicSettings.module.masterModuleID | string | 否 | CC模块ID,master节点转移模块 |
| clusterBasicSettings.module.workerModuleID | string | 否 | CC模块ID,worker节点转移模块 |
| clusterBasicSettings.module.masterModuleName | string | 否 | CC模块名称,master节点转移模块 |
| clusterBasicSettings.module.workerModuleName | string | 否 | CC模块名称,worker节点转移模块 |
| clusterBasicSettings.version | string | 否 | kubernetes使用的版本 |
| clusterBasicSettings.subnetID | string | 否 | 当选择Cilium Overlay网络插件时，TKE会从该子网获取2个IP用来创建内网负载均衡 |
| clusterBasicSettings.clusterTags | map<string, string> | 否 |  |
| clusterBasicSettings.versionName | string | 否 | kubernetes使用的版本名称 |
| clusterBasicSettings.clusterLevel | string | 否 | 集群等级，针对托管集群生效 |
| clusterBasicSettings.upgradePolicy | object | 否 |  |
| clusterBasicSettings.upgradePolicy.supportType | string | 否 | aws EKS升级策略类型(EXTENDED\|STANDARD) |
| clusterBasicSettings.isAutoUpgradeClusterLevel | boolean | 否 | 是否开启自动变配集群等级，针对托管集群生效 |
| clusterAdvanceSettings | object | 否 |  |
| clusterAdvanceSettings.IPVS | boolean | 否 | Kubernetes集群IPVS特性，默认为false |
| clusterAdvanceSettings.enableHa | boolean | 否 | 自建集群是否开启高可用 |
| clusterAdvanceSettings.extraArgs | map<string, string> | 否 |  |
| clusterAdvanceSettings.networkType | string | 否 | 集群网络类型（包括GR(全局路由)和VPC-CNI两种模式，默认为GR.也支持CiliumOverlay模式（(flannel、calico、或者云上自研网络插件等)） |
| clusterAdvanceSettings.auditEnabled | boolean | 否 | 是否开启审计开关 |
| clusterAdvanceSettings.runtimeVersion | string | 否 | 容器运行时版本 |
| clusterAdvanceSettings.containerRuntime | string | 否 | 集群容器运行时实现，可选Docker、Containerd |
| clusterAdvanceSettings.deletionProtection | boolean | 否 | 是否启用集群删除保护 |
| clusterAdvanceSettings.clusterConnectSetting | object | 否 | ClusterConnectSetting ApiServer内外网访问信息 |
| clusterAdvanceSettings.clusterConnectSetting.domain | string | 否 | 用户设置访问端点域名 |
| clusterAdvanceSettings.clusterConnectSetting.internet | object | 否 | InternetAccessible 公网带宽设置 |
| clusterAdvanceSettings.clusterConnectSetting.internet.publicIP | string | 否 | 公网ip地址 |
| clusterAdvanceSettings.clusterConnectSetting.internet.publicIPAssigned | boolean | 否 | 是否分配公网IP。默认为false。 |
| clusterAdvanceSettings.clusterConnectSetting.internet.publicAccessCidrs | string[] | 否 | 允许访问Kubernetes API Server的公网Ip cidr |
| clusterAdvanceSettings.clusterConnectSetting.internet.bandwidthPackageId | string | 否 | 共享带宽包ID |
| clusterAdvanceSettings.clusterConnectSetting.internet.internetChargeType | string | 否 | 网络计费类型。BANDWIDTH_PREPAID：预付费按带宽结算，TRAFFIC_POSTPAID_BY_HOUR：流量按小时后付费，BANDWIDTH_POSTPAID_BY_HOUR：带宽按小时后付费，BANDWIDTH_PACKAGE：带宽包用户 |
| clusterAdvanceSettings.clusterConnectSetting.internet.internetMaxBandwidth | string | 否 | 公网出带宽上限，单位：Mbps。默认值：0Mbps。 |
| clusterAdvanceSettings.clusterConnectSetting.internet.nodePublicIPPrefixID | string | 否 | 节点公网ip前缀ID |
| clusterAdvanceSettings.clusterConnectSetting.subnetId | string | 否 | 集群端口所在的子网ID(开启内网访问所需) |
| clusterAdvanceSettings.clusterConnectSetting.isExtranet | boolean | 否 | isExtranet集群内外网访问(true外网访问 false内网访问, 默认false) |
| clusterAdvanceSettings.clusterConnectSetting.securityGroup | string | 否 | 使用的安全组，只有外网访问需要传递（开启外网访问时必传） |

### 调用示例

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
