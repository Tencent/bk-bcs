### 描述

更新NodeGroup

更新NodeGroup信息。

### 请求方法与路径

`PUT /clustermanager/v1/nodegroup/{nodeGroupID}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | 是 | 节点池 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| desc | string | 否 | 更新节点组描述信息 |
| name | string | 否 | 节点组名称 |
| tags | map<string, string> | 否 |  |
| labels | map<string, string> | 否 |  |
| nodeOS | string | 否 | 新实例选用的系统OS，参照云信息中配置的默认值 |
| region | string | 否 | 节点组所关联区域信息 |
| taints | map<string, string> | 否 |  |
| updater | string | 否 | 信息更新者 |
| provider | string | 否 | NodeGroup具体依赖的云实现方案，用于方案组合与扩展。默认为空，如果要设置，必须是CloudID |
| bkCloudID | integer | 否 | 云区域 ID |
| clusterID | string | 否 | 节点组所关联的集群，该ID为BCS集群ID |
| extraInfo | map<string, string> | 否 |  |
| consumerID | string | 否 | consumerID对接resourceManager模块申请资源使用 |
| autoScaling | object | 否 |  |
| autoScaling.vpcID | string | 否 | 弹性伸缩组所属VPC ID |
| autoScaling.zones | string[] | 否 | 弹性伸缩组扩容实例首选的可用区ID，多个可用区按照先后顺序确认优先级，靠前优先级高 |
| autoScaling.maxSize | integer | 否 | 弹性伸缩组最大实例数 |
| autoScaling.minSize | integer | 否 | 伸缩组最小实例数 |
| autoScaling.subnetIDs | string[] | 否 | 弹性伸缩组扩容实例首选的的子网ID，多个子网ID按照先后顺序确认优先级，靠前优先级高 |
| autoScaling.timeRanges | object[] | 否 | 定时自动扩容集群节点配置信息 |
| autoScaling.timeRanges[].name | string | 否 | 定时扩缩job名称 |
| autoScaling.timeRanges[].zone | string | 否 | 定时cron时区,如果不执行时区则默认是服务所在时区 |
| autoScaling.timeRanges[].schedule | string | 否 | 定时cron时间 |
| autoScaling.timeRanges[].desiredNum | integer | 否 | 期望节点数 |
| autoScaling.autoUpgrade | boolean | 否 | 开启自动升级GKE版本功能,如果集群为发布版本,则强制开启 |
| autoScaling.desiredSize | integer | 否 | 弹性伸缩期望实例数 |
| autoScaling.retryPolicy | string | 否 | 创建实例失败时的重试策略：IMMEDIATE_RETRY(最大5次)，INCREMENTAL_INTERVALS，NO_RETRY。默认值为IMMEDIATE_RETRY。扩容时默认会组合subnet和zone信息逐一尝试实例创建直到最大失败次数或者所有组合全失败。 |
| autoScaling.scalingMode | string | 否 | 扩容模式，CLASSIC_SCALING(默认)：扩容时创建新实例，缩容时销毁实例；WAKE_UP_STOPPED_SCALING：缩容时关机不销毁，扩容时优先唤醒关机实例。 |
| autoScaling.serviceRole | string | 否 | 创建eks节点池时指定的iam角色名称 |
| autoScaling.autoScalingID | string | 否 | 弹性伸缩组ID，信息创建时忽略，该ID为自建ID或者云设施ID |
| autoScaling.autoScalingName | string | 否 | 弹性伸缩组名称 |
| autoScaling.defaultCooldown | integer | 否 | 弹性伸缩组默认扩缩容冷却周期，默认300秒 |
| autoScaling.replaceUnhealthy | boolean | 否 | 开启监控不健康节点替换服务，默认false。连续1分钟ping不通则视为不健康！ |
| autoScaling.multiZoneSubnetPolicy | string | 否 | 可选值：PRIORITY，EQUALITY。PRIORITY：默认在高优先级的子网与可用区创建实例。EQUALITY：所有可用区、子网机会均衡 |
| nodeTemplate | object | 否 | 节点模版, 主要用于对kubernetes集群节点的通用特性设置 |
| nodeTemplate.desc | string | 否 | 节点模板描述信息 |
| nodeTemplate.name | string | 否 | 节点模版名称 |
| nodeTemplate.image | object | 否 | ImageInfo 创建cvm实例的镜像信息 |
| nodeTemplate.image.imageID | string | 否 | 镜像ID，必填字段 |
| nodeTemplate.image.imageOs | string | 否 | 镜像系统 |
| nodeTemplate.image.imageName | string | 否 | 镜像名 |
| nodeTemplate.image.imageType | string | 否 | 镜像类型(PUBLIC_IMAGE/PRIVATE_IMAGE/MARKET_IMAGE/BCS_IMAGE) |
| nodeTemplate.labels | map<string, string> | 否 |  |
| nodeTemplate.module | object | 否 | ModuleInfo 业务模块信息,主要涉及到节点模块转移 |
| nodeTemplate.module.scaleInBizID | string | 否 | 缩容节点CC业务ID, 默认是集群所属业务ID |
| nodeTemplate.module.scaleOutBizID | string | 否 | 扩容节点CC业务ID, 默认是集群所属业务ID |
| nodeTemplate.module.scaleInModuleID | string | 否 | CC模块ID,CA缩容节点转移模块 |
| nodeTemplate.module.scaleOutModuleID | string | 否 | CC模块ID,CA扩容节点转移模块 |
| nodeTemplate.module.scaleInModuleName | string | 否 | CC模块名称,CA缩容节点转移模块 |
| nodeTemplate.module.scaleOutModuleName | string | 否 | CC模块名称,CA扩容节点转移模块 |
| nodeTemplate.nodeOS | string | 否 | 节点模版OS |
| nodeTemplate.taints | object[] | 否 | 新实例初始化taints信息 |
| nodeTemplate.taints[].key | string | 否 | 污点 Key |
| nodeTemplate.taints[].value | string | 否 | 污点 Value |
| nodeTemplate.taints[].effect | string | 否 | 污点效果，(NoSchedule, PreferNoSchedule, NoExecute) |
| nodeTemplate.creator | string | 否 |  |
| nodeTemplate.gpuArgs | object | 否 |  |
| nodeTemplate.gpuArgs.cuda | object | 否 |  |
| nodeTemplate.gpuArgs.cuda.name | string | 否 | 节点模版镜像信息 |
| nodeTemplate.gpuArgs.cuda.version | string | 否 | 节点模版镜像信息 |
| nodeTemplate.gpuArgs.cudnn | object | 否 |  |
| nodeTemplate.gpuArgs.cudnn.name | string | 否 | cuDNN的名字 |
| nodeTemplate.gpuArgs.cudnn.devName | string | 否 | cuDNN的Dev名字 |
| nodeTemplate.gpuArgs.cudnn.docName | string | 否 | cuDNN的Doc名字 |
| nodeTemplate.gpuArgs.cudnn.version | string | 否 | cuDNN的版本 |
| nodeTemplate.gpuArgs.driver | object | 否 |  |
| nodeTemplate.gpuArgs.driver.name | string | 否 | 节点模版镜像信息 |
| nodeTemplate.gpuArgs.driver.version | string | 否 | 节点模版镜像信息 |
| nodeTemplate.gpuArgs.migEnable | boolean | 否 | 是否启用MIG特性 |
| nodeTemplate.gpuArgs.customDriver | object | 否 |  |
| nodeTemplate.gpuArgs.customDriver.address | string | 否 | 自定义GPU驱动地址链接 |
| nodeTemplate.runtime | object | 否 |  |
| nodeTemplate.runtime.runtimeVersion | string | 否 | 运行时版本 |
| nodeTemplate.runtime.containerRuntime | string | 否 | 容器运行时 |
| nodeTemplate.updater | string | 否 |  |
| nodeTemplate.dataDisks | object[] | 否 | 数据盘信息，无默认设置则不购买. 多盘数据盘挂载信息：新建节点时请确保购买CVM的参数传递了购买多个数据盘的信息该参数主要是针对自动生产机器且设置多数据盘场景 |
| nodeTemplate.dataDisks[].diskSize | string | 否 | 数据盘大小，10G起跳，默认为0，为0时不购买 |
| nodeTemplate.dataDisks[].diskType | string | 否 | 数据盘类型，LOCAL_BASIC（默认）,LOCAL_SSD,CLOUD_BASE,CLOUD_SSD,CLOUD_PREMIUM(高性能云硬盘) |
| nodeTemplate.dataDisks[].fileSystem | string | 否 | 文件系统(ext3/ext4/xfs) |
| nodeTemplate.dataDisks[].mountTarget | string | 否 | 挂载目录 |
| nodeTemplate.dataDisks[].diskPartition | string | 否 | 挂载设备名或分区名，当且仅当添加已有节点时需要 |
| nodeTemplate.dataDisks[].autoFormatAndMount | boolean | 否 | 是否自动化格式盘并挂载 |
| nodeTemplate.extraArgs | map<string, string> | 否 |  |
| nodeTemplate.extraInfo | map<string, string> | 否 |  |
| nodeTemplate.projectID | string | 否 | BCS 项目唯一标识，32 位十六进制字符串（如 MD5）。与 projectCode 区别：projectID 为 API 内部标识，projectCode 为人类可读的项目英文编码。 |
| nodeTemplate.createTime | string | 否 |  |
| nodeTemplate.updateTime | string | 否 |  |
| nodeTemplate.userScript | string | 否 | 扩容节点后置脚本, base64编码的用户脚本. k8s组件运行后执行，需要保证脚本的可重入和重试逻辑。如果要求节点需要在进行初始化完成后才可加入调度可配合 unschedulable 参数使用, 在 userScript 最后初始化完成后, 添加 kubectl uncordon nodename --kubeconfig=/root/.kube/config 命令使节点加入调度 |
| nodeTemplate.annotations | map<string, string> | 否 |  |
| nodeTemplate.mountTarget | string | 否 | 节点数据盘挂载点, 默认不挂载数据盘。已格式化的 ext3，ext4，xfs 文件系统的数据盘将直接挂载其他文件系统或未格式化的数据盘将自动格式化为ext4 (tlinux系统格式化成xfs)并挂载。无数据盘或有多块数据盘的云主机此设置不生效。BCS默认/data |
| nodeTemplate.unSchedulable | integer | 否 | 设置加入的节点是否参与调度，默认值0表示参与调度，非0表示不参与调度(加入节点时可覆盖参数) |
| nodeTemplate.maxPodsPerNode | integer | 否 | 每个节点的最大Pod数量 |
| nodeTemplate.nodeTemplateID | string | 否 | 节点模版ID |
| nodeTemplate.skipSystemInit | boolean | 否 | 是否跳过执行系统初始化, 默认执行 |
| nodeTemplate.dockerGraphPath | string | 否 | 节点运行时为docker时设置信息数据目录，BCS默认设置/data/bcs/service/docker |
| nodeTemplate.bcsScaleInAddons | object | 否 | 记录各模块功能自动化行为模板, 对接job系统, 完成自定义操作; 针对不同云的不同操作模版参数需自定义针对大部分操作，仅需要前置动作或后置动作即可. 可自由扩展 |
| nodeTemplate.bcsScaleInAddons.plugins | map<string, object> | 否 |  |
| nodeTemplate.bcsScaleInAddons.plugins.{key}.link | string | 否 | bksops模板链接，用于发起标准运维事务远程调用 |
| nodeTemplate.bcsScaleInAddons.plugins.{key}.params | map<string, string> | 否 |  |
| nodeTemplate.bcsScaleInAddons.plugins.{key}.system | string | 否 | 插件系统，本插件为bksops |
| nodeTemplate.bcsScaleInAddons.plugins.{key}.allowSkipWhenFailed | boolean | 否 | allowSkipWhenFailed插件执行失败时是否允许跳过, 默认不允许跳过 |
| nodeTemplate.bcsScaleInAddons.preActions | string[] | 否 | 行为前置自动化模板列表，action在操作行为前置执行 |
| nodeTemplate.bcsScaleInAddons.postActions | string[] | 否 | 行为后置自动化模板列表，action在操作行为后置执行 |
| nodeTemplate.scaleInPreScript | string | 否 | 缩容节点前置脚本, base64编码的用户脚本. |
| nodeTemplate.bcsScaleOutAddons | object | 否 | 记录各模块功能自动化行为模板, 对接job系统, 完成自定义操作; 针对不同云的不同操作模版参数需自定义针对大部分操作，仅需要前置动作或后置动作即可. 可自由扩展 |
| nodeTemplate.bcsScaleOutAddons.plugins | map<string, object> | 否 |  |
| nodeTemplate.bcsScaleOutAddons.plugins.{key}.link | string | 否 | bksops模板链接，用于发起标准运维事务远程调用 |
| nodeTemplate.bcsScaleOutAddons.plugins.{key}.params | map<string, string> | 否 |  |
| nodeTemplate.bcsScaleOutAddons.plugins.{key}.system | string | 否 | 插件系统，本插件为bksops |
| nodeTemplate.bcsScaleOutAddons.plugins.{key}.allowSkipWhenFailed | boolean | 否 | allowSkipWhenFailed插件执行失败时是否允许跳过, 默认不允许跳过 |
| nodeTemplate.bcsScaleOutAddons.preActions | string[] | 否 | 行为前置自动化模板列表，action在操作行为前置执行 |
| nodeTemplate.bcsScaleOutAddons.postActions | string[] | 否 | 行为后置自动化模板列表，action在操作行为后置执行 |
| nodeTemplate.scaleInPostScript | string | 否 | 缩容节点后置脚本, base64编码的用户脚本. |
| nodeTemplate.preStartUserScript | string | 否 | 扩容节点前置脚本, base64 编码的用户脚本. 在初始化节点之前执行，注意目前只对添加已有节点生效 |
| nodeTemplate.scaleInExtraAddons | object | 否 | 记录各模块功能自动化行为模板, 对接job系统, 完成自定义操作; 针对不同云的不同操作模版参数需自定义针对大部分操作，仅需要前置动作或后置动作即可. 可自由扩展 |
| nodeTemplate.scaleInExtraAddons.plugins | map<string, object> | 否 |  |
| nodeTemplate.scaleInExtraAddons.plugins.{key}.link | string | 否 | bksops模板链接，用于发起标准运维事务远程调用 |
| nodeTemplate.scaleInExtraAddons.plugins.{key}.params | map<string, string> | 否 |  |
| nodeTemplate.scaleInExtraAddons.plugins.{key}.system | string | 否 | 插件系统，本插件为bksops |
| nodeTemplate.scaleInExtraAddons.plugins.{key}.allowSkipWhenFailed | boolean | 否 | allowSkipWhenFailed插件执行失败时是否允许跳过, 默认不允许跳过 |
| nodeTemplate.scaleInExtraAddons.preActions | string[] | 否 | 行为前置自动化模板列表，action在操作行为前置执行 |
| nodeTemplate.scaleInExtraAddons.postActions | string[] | 否 | 行为后置自动化模板列表，action在操作行为后置执行 |
| nodeTemplate.scaleOutExtraAddons | object | 否 | 记录各模块功能自动化行为模板, 对接job系统, 完成自定义操作; 针对不同云的不同操作模版参数需自定义针对大部分操作，仅需要前置动作或后置动作即可. 可自由扩展 |
| nodeTemplate.scaleOutExtraAddons.plugins | map<string, object> | 否 |  |
| nodeTemplate.scaleOutExtraAddons.plugins.{key}.link | string | 否 | bksops模板链接，用于发起标准运维事务远程调用 |
| nodeTemplate.scaleOutExtraAddons.plugins.{key}.params | map<string, string> | 否 |  |
| nodeTemplate.scaleOutExtraAddons.plugins.{key}.system | string | 否 | 插件系统，本插件为bksops |
| nodeTemplate.scaleOutExtraAddons.plugins.{key}.allowSkipWhenFailed | boolean | 否 | allowSkipWhenFailed插件执行失败时是否允许跳过, 默认不允许跳过 |
| nodeTemplate.scaleOutExtraAddons.preActions | string[] | 否 | 行为前置自动化模板列表，action在操作行为前置执行 |
| nodeTemplate.scaleOutExtraAddons.postActions | string[] | 否 | 行为后置自动化模板列表，action在操作行为后置执行 |
| nodeTemplate.allowSkipScaleInWhenFailed | boolean | 否 | 缩容失败时是否允许跳过流程, 默认不允许跳过 |
| nodeTemplate.allowSkipScaleOutWhenFailed | boolean | 否 | 扩容失败时是否允许跳过流程, 默认不允许跳过 |
| cloudAreaName | string | 否 | 云区域名称 |
| launchTemplate | object | 否 |  |
| launchTemplate.CPU | integer | 否 | 机型CPU信息，与机型instanceType互斥，比instanceType优先级高 |
| launchTemplate.GPU | integer | 否 | 机型GPU信息，与机型instanceType互斥，比instanceType优先级高，可以会为0 |
| launchTemplate.Mem | integer | 否 | 机型Mem信息，与机型instanceType互斥，比instanceType优先级高 |
| launchTemplate.charge | object | 否 |  |
| launchTemplate.charge.period | integer | 否 | 购买实例的时长，单位：月。取值范围：1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 24, 36, 48, 60。 |
| launchTemplate.charge.renewFlag | string | 否 | 自动续费标识。取值范围：NOTIFY_AND_AUTO_RENEW：通知过期且自动续费; NOTIFY_AND_MANUAL_RENEW：通知过期不自动续费;DISABLE_NOTIFY_AND_MANUAL_RENEW：不通知过期不自动续费. 默认取值：NOTIFY_AND_MANUAL_RENEW。若该参数指定为NOTIFY_AND_AUTO_RENEW，在账户余额充足的情况下，实例到期后将按月自动续费。 |
| launchTemplate.keyPair | object | 否 |  |
| launchTemplate.keyPair.keyID | string | 否 | 密钥ID，必填字段 |
| launchTemplate.keyPair.keyPublic | string | 否 | key公钥信息(base64存储) |
| launchTemplate.keyPair.keySecret | string | 否 | key私钥信息(base64存储) |
| launchTemplate.selector | map<string, string> | 否 |  |
| launchTemplate.userData | string | 否 | 经过 Base64 编码后的自定义数据，最大长度不超过16KB。 |
| launchTemplate.dataDisks | object[] | 否 | 数据盘信息，无默认设置则不购买 |
| launchTemplate.dataDisks[].diskSize | string | 否 | 数据盘大小，10G起跳，默认为0，为0时不购买 |
| launchTemplate.dataDisks[].diskType | string | 否 | 数据盘类型，LOCAL_BASIC（默认）,LOCAL_SSD,CLOUD_BASE,CLOUD_SSD,CLOUD_PREMIUM(高性能云硬盘) |
| launchTemplate.imageInfo | object | 否 | ImageInfo 创建cvm实例的镜像信息 |
| launchTemplate.imageInfo.imageID | string | 否 | 镜像ID，必填字段 |
| launchTemplate.imageInfo.imageOs | string | 否 | 镜像系统 |
| launchTemplate.imageInfo.imageName | string | 否 | 镜像名 |
| launchTemplate.imageInfo.imageType | string | 否 | 镜像类型(PUBLIC_IMAGE/PRIVATE_IMAGE/MARKET_IMAGE/BCS_IMAGE) |
| launchTemplate.projectID | string | 否 | 项目标识（该配置中可能指蓝鲸项目等，非 BCS 项目时含义以实际业务为准）。BCS 场景下为 32 位十六进制字符串；与 projectCode 区别：projectID 为内部标识，projectCode 为人类可读的项目英文编码。 |
| launchTemplate.networkTag | string[] | 否 | 网络标记，标记代表应用于每个节点的防火墙规则 |
| launchTemplate.systemDisk | object | 否 | DataDisk 数据盘定义 |
| launchTemplate.systemDisk.diskSize | string | 否 | 数据盘大小，10G起跳，默认为0，为0时不购买 |
| launchTemplate.systemDisk.diskType | string | 否 | 数据盘类型，LOCAL_BASIC（默认）,LOCAL_SSD,CLOUD_BASE,CLOUD_SSD,CLOUD_PREMIUM(高性能云硬盘) |
| launchTemplate.instanceType | string | 否 | 机型信息字符串，若配置CPU和内存，该值不强制，默认自行向上就近匹配机型信息 |
| launchTemplate.internetAccess | object | 否 | InternetAccessible 公网带宽设置 |
| launchTemplate.internetAccess.publicIP | string | 否 | 公网ip地址 |
| launchTemplate.internetAccess.publicIPAssigned | boolean | 否 | 是否分配公网IP。默认为false。 |
| launchTemplate.internetAccess.publicAccessCidrs | string[] | 否 | 允许访问Kubernetes API Server的公网Ip cidr |
| launchTemplate.internetAccess.bandwidthPackageId | string | 否 | 共享带宽包ID |
| launchTemplate.internetAccess.internetChargeType | string | 否 | 网络计费类型。BANDWIDTH_PREPAID：预付费按带宽结算，TRAFFIC_POSTPAID_BY_HOUR：流量按小时后付费，BANDWIDTH_POSTPAID_BY_HOUR：带宽按小时后付费，BANDWIDTH_PACKAGE：带宽包用户 |
| launchTemplate.internetAccess.internetMaxBandwidth | string | 否 | 公网出带宽上限，单位：Mbps。默认值：0Mbps。 |
| launchTemplate.internetAccess.nodePublicIPPrefixID | string | 否 | 节点公网ip前缀ID |
| launchTemplate.isMonitorService | boolean | 否 | 新实例启动时的是否开启云监控, 选填 默认开启 |
| launchTemplate.securityGroupIDs | string[] | 否 | 新实例安全组关联的ID列表，如果不填写，BCS默认使用各云信息配置中预留的信息 |
| launchTemplate.initLoginPassword | string | 否 | 新实例初始设置password |
| launchTemplate.initLoginUsername | string | 否 | 新实例初始设置username |
| launchTemplate.isSecurityService | boolean | 否 | 新实例启动时的是否开启云安全, 选填 yunti默认关闭 |
| launchTemplate.instanceChargeType | string | 否 | 机型计费模型，POSTPAID_BY_HOUR按小时后付费，SPOTPAID竞价付费，PREPAID包年包月。如不设置，BCS暂时默认提供包年包月的类型 |
| launchTemplate.launchConfigureName | string | 否 | 配置模板名称 |
| launchTemplate.launchConfigurationID | string | 否 | 节点配置模板ID，自建ID或者云上ID |
| onlyUpdateInfo | boolean | 否 | onlyUpdateInfo仅更新数据,不执行流程 |
| enableAutoscale | boolean | 否 | 是否开启弹性伸缩，默认false |

### 调用示例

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
