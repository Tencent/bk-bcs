### 描述

创建Cluster

创建Cluster，集群类型兼容联邦集群和独立集群。

### 请求方法与路径

`POST /clustermanager/v1/cluster`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

无

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| nodes | string[] | 否 | 集群node IP列表 |
| vpcID | string | 否 | 集群私有网络id，云上集群填写 |
| labels | map<string, string> | 否 |  |
| master | string[] | 否 | 集群master IP列表 |
| region | string | 是 | 集群所在地域 |
| status | string | 否 | 创建集群导入集群数据时设置集群状态,默认情况下设置空即可,仅onlyCreateInfo为true时起作用 |
| cloudID | string | 否 | kubernetes集群上资源ID |
| creator | string | 是 | 创建人 |
| isMixed | boolean | 否 | 标记该集群是否是混部集群, 默认是false |
| moduleID | string | 否 | 集群模块ID(CA添加节点时模块转移)(废弃) |
| provider | string | 是 | 集群提供者，云模板ID，影响具体云设施管理流程 |
| bcsAddons | map<string, object> | 否 |  |
| bcsAddons.{key}.link | string | 否 | bksops模板链接，用于发起标准运维事务远程调用 |
| bcsAddons.{key}.params | map<string, string> | 否 |  |
| bcsAddons.{key}.system | string | 否 | 插件系统，本插件为bksops |
| bcsAddons.{key}.allowSkipWhenFailed | boolean | 否 | allowSkipWhenFailed插件执行失败时是否允许跳过, 默认不允许跳过 |
| clusterID | string | 是 | 集群ID，例如BCS-K8S-000000(写入信息时直接指定clusterID，新创建时需平台生成) |
| extraInfo | map<string, string> | 否 |  |
| instances | object[] | 否 | 创建集群时 autoGenerateMasterNodes 为true, 系统自动生成master节点, 需要指定instances生成的配置信息,支持不同可用区实例 |
| instances[].CPU | integer | 否 | 机型CPU信息，与机型instanceType互斥，比instanceType优先级高 |
| instances[].GPU | integer | 否 | 机型GPU信息，与机型instanceType互斥，比instanceType优先级高，可以会为0 |
| instances[].Mem | integer | 否 | 机型Mem信息，与机型instanceType互斥，比instanceType优先级高 |
| instances[].zone | string | 否 | 可用区域 |
| instances[].vpcID | string | 否 | 私有网络ID |
| instances[].charge | object | 否 |  |
| instances[].charge.period | integer | 否 | 购买实例的时长，单位：月。取值范围：1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 24, 36, 48, 60。 |
| instances[].charge.renewFlag | string | 否 | 自动续费标识。取值范围：NOTIFY_AND_AUTO_RENEW：通知过期且自动续费; NOTIFY_AND_MANUAL_RENEW：通知过期不自动续费;DISABLE_NOTIFY_AND_MANUAL_RENEW：不通知过期不自动续费. 默认取值：NOTIFY_AND_MANUAL_RENEW。若该参数指定为NOTIFY_AND_AUTO_RENEW，在账户余额充足的情况下，实例到期后将按月自动续费。 |
| instances[].region | string | 否 | instance地域信息 |
| instances[].keyPair | object | 否 |  |
| instances[].keyPair.keyID | string | 否 | 密钥ID，必填字段 |
| instances[].keyPair.keyPublic | string | 否 | key公钥信息(base64存储) |
| instances[].keyPair.keySecret | string | 否 | key私钥信息(base64存储) |
| instances[].applyNum | integer | 否 | 申请实例数量 |
| instances[].nodeRole | string | 否 | 节点角色, 取值:MASTER_ETCD, WORKER。MASTER_ETCD只有在创建 INDEPENDENT_CLUSTER 独立集群时需要指定 |
| instances[].subnetID | string | 否 | 子网ID, 和可用区域一一对应 |
| instances[].dataDisks | object[] | 否 | 数据盘信息，无默认设置则不购买(已废弃掉，统一通过 CloudDataDisk字段兼容) |
| instances[].dataDisks[].diskSize | string | 否 | 数据盘大小，10G起跳，默认为0，为0时不购买 |
| instances[].dataDisks[].diskType | string | 否 | 数据盘类型，LOCAL_BASIC（默认）,LOCAL_SSD,CLOUD_BASE,CLOUD_SSD,CLOUD_PREMIUM(高性能云硬盘) |
| instances[].imageInfo | object | 否 | ImageInfo 创建cvm实例的镜像信息 |
| instances[].imageInfo.imageID | string | 否 | 镜像ID，必填字段 |
| instances[].imageInfo.imageOs | string | 否 | 镜像系统 |
| instances[].imageInfo.imageName | string | 否 | 镜像名 |
| instances[].imageInfo.imageType | string | 否 | 镜像类型(PUBLIC_IMAGE/PRIVATE_IMAGE/MARKET_IMAGE/BCS_IMAGE) |
| instances[].systemDisk | object | 否 | DataDisk 数据盘定义 |
| instances[].systemDisk.diskSize | string | 否 | 数据盘大小，10G起跳，默认为0，为0时不购买 |
| instances[].systemDisk.diskType | string | 否 | 数据盘类型，LOCAL_BASIC（默认）,LOCAL_SSD,CLOUD_BASE,CLOUD_SSD,CLOUD_PREMIUM(高性能云硬盘) |
| instances[].instanceType | string | 否 | 机型信息字符串，若配置CPU和内存，该值不强制，默认自行向上就近匹配机型信息 |
| instances[].cloudDataDisks | object[] | 否 | 节点数据盘信息(包含磁盘挂载信息以及格式化信息，用户若不需要可自行处理格式化挂载)，无默认设置则不购买 |
| instances[].cloudDataDisks[].diskSize | string | 否 | 数据盘大小，10G起跳，默认为0，为0时不购买 |
| instances[].cloudDataDisks[].diskType | string | 否 | 数据盘类型，LOCAL_BASIC（默认）,LOCAL_SSD,CLOUD_BASE,CLOUD_SSD,CLOUD_PREMIUM(高性能云硬盘) |
| instances[].cloudDataDisks[].fileSystem | string | 否 | 文件系统(ext3/ext4/xfs) |
| instances[].cloudDataDisks[].mountTarget | string | 否 | 挂载目录 |
| instances[].cloudDataDisks[].diskPartition | string | 否 | 挂载设备名或分区名，当且仅当添加已有节点时需要 |
| instances[].cloudDataDisks[].autoFormatAndMount | boolean | 否 | 是否自动化格式盘并挂载 |
| instances[].internetAccess | object | 否 | InternetAccessible 公网带宽设置 |
| instances[].internetAccess.publicIP | string | 否 | 公网ip地址 |
| instances[].internetAccess.publicIPAssigned | boolean | 否 | 是否分配公网IP。默认为false。 |
| instances[].internetAccess.publicAccessCidrs | string[] | 否 | 允许访问Kubernetes API Server的公网Ip cidr |
| instances[].internetAccess.bandwidthPackageId | string | 否 | 共享带宽包ID |
| instances[].internetAccess.internetChargeType | string | 否 | 网络计费类型。BANDWIDTH_PREPAID：预付费按带宽结算，TRAFFIC_POSTPAID_BY_HOUR：流量按小时后付费，BANDWIDTH_POSTPAID_BY_HOUR：带宽按小时后付费，BANDWIDTH_PACKAGE：带宽包用户 |
| instances[].internetAccess.internetMaxBandwidth | string | 否 | 公网出带宽上限，单位：Mbps。默认值：0Mbps。 |
| instances[].internetAccess.nodePublicIPPrefixID | string | 否 | 节点公网ip前缀ID |
| instances[].dockerGraphPath | string | 否 | 节点运行时容器目录，BCS默认设置/data/bcs/service/docker |
| instances[].isMonitorService | boolean | 否 | 新实例启动时的是否开启云监控, 选填 默认开启 |
| instances[].securityGroupIDs | string[] | 否 | 新实例安全组关联的ID列表，如果不填写，使用系统默认的安全组信息 |
| instances[].initLoginPassword | string | 否 | 新实例初始设置password,如果不设置系统自动生成 |
| instances[].initLoginUsername | string | 否 | 新实例初始设置username |
| instances[].isSecurityService | boolean | 否 | 新实例启动时的是否开启云安全, 选填 qcloud默认开启 |
| instances[].instanceChargeType | string | 否 | 机型计费模型，tencentCloud包含POSTPAID_BY_HOUR按小时后付费，SPOTPAID竞价付费，PREPAID包年包月。aws包含ON_DEMAND按需付费,SPOT竞价付费。如不设置，BCS暂时默认提供包年包月的类型 |
| is_shared | boolean | 否 | 是否为共享集群,默认false |
| projectID | string | 是 | BCS 项目唯一标识，32 位十六进制字符串（如 MD5）。与 projectCode 区别：projectID 为 API 内部标识，projectCode 为人类可读的项目英文编码。 |
| businessID | string | 是 | CMDB业务ID |
| engineType | string | 是 | 引擎类型，默认k8s |
| manageType | string | 否 | 集群管理类型，公有云时生效，MANAGED_CLUSTER(云上托管集群)，默认是 INDEPENDENT_CLUSTER(独立集群，自行维护) |
| nodeGroups | object[] | 否 | 创建集群时的节点池信息 |
| nodeGroups[].area | object | 否 |  |
| nodeGroups[].area.bkCloudID | integer | 否 | 云区域 ID |
| nodeGroups[].area.bkCloudName | string | 否 | 云区域名称 |
| nodeGroups[].name | string | 否 | 节点组名称 |
| nodeGroups[].tags | map<string, string> | 否 |  |
| nodeGroups[].labels | map<string, string> | 否 |  |
| nodeGroups[].nodeOS | string | 否 | 新实例选用的系统OS，参照云信息中配置的默认值 |
| nodeGroups[].region | string | 否 | 节点组所关联区域信息 |
| nodeGroups[].status | string | 否 | 节点组状态，可能状态CREATING，RUNNING，DELETING，FALURE，INITIALIZATION，DELETED |
| nodeGroups[].taints | map<string, string> | 否 |  |
| nodeGroups[].creator | string | 否 |  |
| nodeGroups[].updater | string | 否 |  |
| nodeGroups[].provider | string | 否 | NodeGroup具体实现，用于覆盖所属cluster中定义的provider信息调整实现的细节。便于在一个云环境中扩展自定义的模板，使用不同 |
| nodeGroups[].clusterID | string | 否 | 节点组所关联的集群，该ID为BCS集群ID |
| nodeGroups[].extraInfo | map<string, string> | 否 |  |
| nodeGroups[].projectID | string | 否 | BCS 项目唯一标识，32 位十六进制字符串（如 MD5）。与 projectCode 区别：projectID 为 API 内部标识，projectCode 为人类可读的项目英文编码。需与集群所属项目一致。 |
| nodeGroups[].consumerID | string | 否 | consumerID对接resourceManager模块申请资源使用 |
| nodeGroups[].createTime | string | 否 |  |
| nodeGroups[].updateTime | string | 否 |  |
| nodeGroups[].autoScaling | object | 否 |  |
| nodeGroups[].autoScaling.vpcID | string | 否 | 弹性伸缩组所属VPC ID |
| nodeGroups[].autoScaling.zones | string[] | 否 | 弹性伸缩组扩容实例首选的可用区ID，多个可用区按照先后顺序确认优先级，靠前优先级高 |
| nodeGroups[].autoScaling.maxSize | integer | 否 | 弹性伸缩组最大实例数 |
| nodeGroups[].autoScaling.minSize | integer | 否 | 伸缩组最小实例数 |
| nodeGroups[].autoScaling.subnetIDs | string[] | 否 | 弹性伸缩组扩容实例首选的的子网ID，多个子网ID按照先后顺序确认优先级，靠前优先级高 |
| nodeGroups[].autoScaling.timeRanges | object[] | 否 | 定时自动扩容集群节点配置信息 |
| nodeGroups[].autoScaling.timeRanges[].name | string | 否 | 定时扩缩job名称 |
| nodeGroups[].autoScaling.timeRanges[].zone | string | 否 | 定时cron时区,如果不执行时区则默认是服务所在时区 |
| nodeGroups[].autoScaling.timeRanges[].schedule | string | 否 | 定时cron时间 |
| nodeGroups[].autoScaling.timeRanges[].desiredNum | integer | 否 | 期望节点数 |
| nodeGroups[].autoScaling.autoUpgrade | boolean | 否 | 开启自动升级GKE版本功能,如果集群为发布版本,则强制开启 |
| nodeGroups[].autoScaling.desiredSize | integer | 否 | 弹性伸缩期望实例数 |
| nodeGroups[].autoScaling.retryPolicy | string | 否 | 创建实例失败时的重试策略：IMMEDIATE_RETRY(最大5次)，INCREMENTAL_INTERVALS，NO_RETRY。默认值为IMMEDIATE_RETRY。扩容时默认会组合subnet和zone信息逐一尝试实例创建直到最大失败次数或者所有组合全失败。 |
| nodeGroups[].autoScaling.scalingMode | string | 否 | 扩容模式，CLASSIC_SCALING(默认)：扩容时创建新实例，缩容时销毁实例；WAKE_UP_STOPPED_SCALING：缩容时关机不销毁，扩容时优先唤醒关机实例。 |
| nodeGroups[].autoScaling.serviceRole | string | 否 | 创建eks节点池时指定的iam角色名称 |
| nodeGroups[].autoScaling.autoScalingID | string | 否 | 弹性伸缩组ID，信息创建时忽略，该ID为自建ID或者云设施ID |
| nodeGroups[].autoScaling.autoScalingName | string | 否 | 弹性伸缩组名称 |
| nodeGroups[].autoScaling.defaultCooldown | integer | 否 | 弹性伸缩组默认扩缩容冷却周期，默认300秒 |
| nodeGroups[].autoScaling.replaceUnhealthy | boolean | 否 | 开启监控不健康节点替换服务，默认false。连续1分钟ping不通则视为不健康！ |
| nodeGroups[].autoScaling.multiZoneSubnetPolicy | string | 否 | 可选值：PRIORITY，EQUALITY。PRIORITY：默认在高优先级的子网与可用区创建实例。EQUALITY：所有可用区、子网机会均衡 |
| nodeGroups[].nodeGroupID | string | 否 | 节点组ID |
| nodeGroups[].nodeTemplate | object | 否 | 节点模版, 主要用于对kubernetes集群节点的通用特性设置 |
| nodeGroups[].nodeTemplate.desc | string | 否 | 节点模板描述信息 |
| nodeGroups[].nodeTemplate.name | string | 否 | 节点模版名称 |
| nodeGroups[].nodeTemplate.image | object | 否 | ImageInfo 创建cvm实例的镜像信息 |
| nodeGroups[].nodeTemplate.image.imageID | string | 否 | 镜像ID，必填字段 |
| nodeGroups[].nodeTemplate.image.imageOs | string | 否 | 镜像系统 |
| nodeGroups[].nodeTemplate.image.imageName | string | 否 | 镜像名 |
| nodeGroups[].nodeTemplate.image.imageType | string | 否 | 镜像类型(PUBLIC_IMAGE/PRIVATE_IMAGE/MARKET_IMAGE/BCS_IMAGE) |
| nodeGroups[].nodeTemplate.labels | map<string, string> | 否 |  |
| nodeGroups[].nodeTemplate.module | object | 否 | ModuleInfo 业务模块信息,主要涉及到节点模块转移 |
| nodeGroups[].nodeTemplate.module.scaleInBizID | string | 否 | 缩容节点CC业务ID, 默认是集群所属业务ID |
| nodeGroups[].nodeTemplate.module.scaleOutBizID | string | 否 | 扩容节点CC业务ID, 默认是集群所属业务ID |
| nodeGroups[].nodeTemplate.module.scaleInModuleID | string | 否 | CC模块ID,CA缩容节点转移模块 |
| nodeGroups[].nodeTemplate.module.scaleOutModuleID | string | 否 | CC模块ID,CA扩容节点转移模块 |
| nodeGroups[].nodeTemplate.module.scaleInModuleName | string | 否 | CC模块名称,CA缩容节点转移模块 |
| nodeGroups[].nodeTemplate.module.scaleOutModuleName | string | 否 | CC模块名称,CA扩容节点转移模块 |
| nodeGroups[].nodeTemplate.nodeOS | string | 否 | 节点模版OS |
| nodeGroups[].nodeTemplate.taints | object[] | 否 | 新实例初始化taints信息 |
| nodeGroups[].nodeTemplate.taints[].key | string | 否 | 污点 Key |
| nodeGroups[].nodeTemplate.taints[].value | string | 否 | 污点 Value |
| nodeGroups[].nodeTemplate.taints[].effect | string | 否 | 污点效果，(NoSchedule, PreferNoSchedule, NoExecute) |
| nodeGroups[].nodeTemplate.creator | string | 否 |  |
| nodeGroups[].nodeTemplate.gpuArgs | object | 否 |  |
| nodeGroups[].nodeTemplate.gpuArgs.cuda | object | 否 |  |
| nodeGroups[].nodeTemplate.gpuArgs.cuda.name | string | 否 | 节点模版镜像信息 |
| nodeGroups[].nodeTemplate.gpuArgs.cuda.version | string | 否 | 节点模版镜像信息 |
| nodeGroups[].nodeTemplate.gpuArgs.cudnn | object | 否 |  |
| nodeGroups[].nodeTemplate.gpuArgs.cudnn.name | string | 否 | cuDNN的名字 |
| nodeGroups[].nodeTemplate.gpuArgs.cudnn.devName | string | 否 | cuDNN的Dev名字 |
| nodeGroups[].nodeTemplate.gpuArgs.cudnn.docName | string | 否 | cuDNN的Doc名字 |
| nodeGroups[].nodeTemplate.gpuArgs.cudnn.version | string | 否 | cuDNN的版本 |
| nodeGroups[].nodeTemplate.gpuArgs.driver | object | 否 |  |
| nodeGroups[].nodeTemplate.gpuArgs.driver.name | string | 否 | 节点模版镜像信息 |
| nodeGroups[].nodeTemplate.gpuArgs.driver.version | string | 否 | 节点模版镜像信息 |
| nodeGroups[].nodeTemplate.gpuArgs.migEnable | boolean | 否 | 是否启用MIG特性 |
| nodeGroups[].nodeTemplate.gpuArgs.customDriver | object | 否 |  |
| nodeGroups[].nodeTemplate.gpuArgs.customDriver.address | string | 否 | 自定义GPU驱动地址链接 |
| nodeGroups[].nodeTemplate.runtime | object | 否 |  |
| nodeGroups[].nodeTemplate.runtime.runtimeVersion | string | 否 | 运行时版本 |
| nodeGroups[].nodeTemplate.runtime.containerRuntime | string | 否 | 容器运行时 |
| nodeGroups[].nodeTemplate.updater | string | 否 |  |
| nodeGroups[].nodeTemplate.dataDisks | object[] | 否 | 数据盘信息，无默认设置则不购买. 多盘数据盘挂载信息：新建节点时请确保购买CVM的参数传递了购买多个数据盘的信息该参数主要是针对自动生产机器且设置多数据盘场景 |
| nodeGroups[].nodeTemplate.dataDisks[].diskSize | string | 否 | 数据盘大小，10G起跳，默认为0，为0时不购买 |
| nodeGroups[].nodeTemplate.dataDisks[].diskType | string | 否 | 数据盘类型，LOCAL_BASIC（默认）,LOCAL_SSD,CLOUD_BASE,CLOUD_SSD,CLOUD_PREMIUM(高性能云硬盘) |
| nodeGroups[].nodeTemplate.dataDisks[].fileSystem | string | 否 | 文件系统(ext3/ext4/xfs) |
| nodeGroups[].nodeTemplate.dataDisks[].mountTarget | string | 否 | 挂载目录 |
| nodeGroups[].nodeTemplate.dataDisks[].diskPartition | string | 否 | 挂载设备名或分区名，当且仅当添加已有节点时需要 |
| nodeGroups[].nodeTemplate.dataDisks[].autoFormatAndMount | boolean | 否 | 是否自动化格式盘并挂载 |
| nodeGroups[].nodeTemplate.extraArgs | map<string, string> | 否 |  |
| nodeGroups[].nodeTemplate.extraInfo | map<string, string> | 否 |  |
| nodeGroups[].nodeTemplate.projectID | string | 否 | BCS 项目唯一标识，32 位十六进制字符串（如 MD5）。与 projectCode 区别：projectID 为 API 内部标识，projectCode 为人类可读的项目英文编码。 |
| nodeGroups[].nodeTemplate.createTime | string | 否 |  |
| nodeGroups[].nodeTemplate.updateTime | string | 否 |  |
| nodeGroups[].nodeTemplate.userScript | string | 否 | 扩容节点后置脚本, base64编码的用户脚本. k8s组件运行后执行，需要保证脚本的可重入和重试逻辑。如果要求节点需要在进行初始化完成后才可加入调度可配合 unschedulable 参数使用, 在 userScript 最后初始化完成后, 添加 kubectl uncordon nodename --kubeconfig=/root/.kube/config 命令使节点加入调度 |
| nodeGroups[].nodeTemplate.annotations | map<string, string> | 否 |  |
| nodeGroups[].nodeTemplate.mountTarget | string | 否 | 节点数据盘挂载点, 默认不挂载数据盘。已格式化的 ext3，ext4，xfs 文件系统的数据盘将直接挂载其他文件系统或未格式化的数据盘将自动格式化为ext4 (tlinux系统格式化成xfs)并挂载。无数据盘或有多块数据盘的云主机此设置不生效。BCS默认/data |
| nodeGroups[].nodeTemplate.unSchedulable | integer | 否 | 设置加入的节点是否参与调度，默认值0表示参与调度，非0表示不参与调度(加入节点时可覆盖参数) |
| nodeGroups[].nodeTemplate.maxPodsPerNode | integer | 否 | 每个节点的最大Pod数量 |
| nodeGroups[].nodeTemplate.nodeTemplateID | string | 否 | 节点模版ID |
| nodeGroups[].nodeTemplate.skipSystemInit | boolean | 否 | 是否跳过执行系统初始化, 默认执行 |
| nodeGroups[].nodeTemplate.dockerGraphPath | string | 否 | 节点运行时为docker时设置信息数据目录，BCS默认设置/data/bcs/service/docker |
| nodeGroups[].nodeTemplate.bcsScaleInAddons | object | 否 | 记录各模块功能自动化行为模板, 对接job系统, 完成自定义操作; 针对不同云的不同操作模版参数需自定义针对大部分操作，仅需要前置动作或后置动作即可. 可自由扩展 |
| nodeGroups[].nodeTemplate.bcsScaleInAddons.plugins | map<string, object> | 否 |  |
| nodeGroups[].nodeTemplate.bcsScaleInAddons.plugins.{key}.link | string | 否 | bksops模板链接，用于发起标准运维事务远程调用 |
| nodeGroups[].nodeTemplate.bcsScaleInAddons.plugins.{key}.params | map<string, string> | 否 |  |
| nodeGroups[].nodeTemplate.bcsScaleInAddons.plugins.{key}.system | string | 否 | 插件系统，本插件为bksops |
| nodeGroups[].nodeTemplate.bcsScaleInAddons.plugins.{key}.allowSkipWhenFailed | boolean | 否 | allowSkipWhenFailed插件执行失败时是否允许跳过, 默认不允许跳过 |
| nodeGroups[].nodeTemplate.bcsScaleInAddons.preActions | string[] | 否 | 行为前置自动化模板列表，action在操作行为前置执行 |
| nodeGroups[].nodeTemplate.bcsScaleInAddons.postActions | string[] | 否 | 行为后置自动化模板列表，action在操作行为后置执行 |
| nodeGroups[].nodeTemplate.scaleInPreScript | string | 否 | 缩容节点前置脚本, base64编码的用户脚本. |
| nodeGroups[].nodeTemplate.bcsScaleOutAddons | object | 否 | 记录各模块功能自动化行为模板, 对接job系统, 完成自定义操作; 针对不同云的不同操作模版参数需自定义针对大部分操作，仅需要前置动作或后置动作即可. 可自由扩展 |
| nodeGroups[].nodeTemplate.bcsScaleOutAddons.plugins | map<string, object> | 否 |  |
| nodeGroups[].nodeTemplate.bcsScaleOutAddons.plugins.{key}.link | string | 否 | bksops模板链接，用于发起标准运维事务远程调用 |
| nodeGroups[].nodeTemplate.bcsScaleOutAddons.plugins.{key}.params | map<string, string> | 否 |  |
| nodeGroups[].nodeTemplate.bcsScaleOutAddons.plugins.{key}.system | string | 否 | 插件系统，本插件为bksops |
| nodeGroups[].nodeTemplate.bcsScaleOutAddons.plugins.{key}.allowSkipWhenFailed | boolean | 否 | allowSkipWhenFailed插件执行失败时是否允许跳过, 默认不允许跳过 |
| nodeGroups[].nodeTemplate.bcsScaleOutAddons.preActions | string[] | 否 | 行为前置自动化模板列表，action在操作行为前置执行 |
| nodeGroups[].nodeTemplate.bcsScaleOutAddons.postActions | string[] | 否 | 行为后置自动化模板列表，action在操作行为后置执行 |
| nodeGroups[].nodeTemplate.scaleInPostScript | string | 否 | 缩容节点后置脚本, base64编码的用户脚本. |
| nodeGroups[].nodeTemplate.preStartUserScript | string | 否 | 扩容节点前置脚本, base64 编码的用户脚本. 在初始化节点之前执行，注意目前只对添加已有节点生效 |
| nodeGroups[].nodeTemplate.scaleInExtraAddons | object | 否 | 记录各模块功能自动化行为模板, 对接job系统, 完成自定义操作; 针对不同云的不同操作模版参数需自定义针对大部分操作，仅需要前置动作或后置动作即可. 可自由扩展 |
| nodeGroups[].nodeTemplate.scaleInExtraAddons.plugins | map<string, object> | 否 |  |
| nodeGroups[].nodeTemplate.scaleInExtraAddons.plugins.{key}.link | string | 否 | bksops模板链接，用于发起标准运维事务远程调用 |
| nodeGroups[].nodeTemplate.scaleInExtraAddons.plugins.{key}.params | map<string, string> | 否 |  |
| nodeGroups[].nodeTemplate.scaleInExtraAddons.plugins.{key}.system | string | 否 | 插件系统，本插件为bksops |
| nodeGroups[].nodeTemplate.scaleInExtraAddons.plugins.{key}.allowSkipWhenFailed | boolean | 否 | allowSkipWhenFailed插件执行失败时是否允许跳过, 默认不允许跳过 |
| nodeGroups[].nodeTemplate.scaleInExtraAddons.preActions | string[] | 否 | 行为前置自动化模板列表，action在操作行为前置执行 |
| nodeGroups[].nodeTemplate.scaleInExtraAddons.postActions | string[] | 否 | 行为后置自动化模板列表，action在操作行为后置执行 |
| nodeGroups[].nodeTemplate.scaleOutExtraAddons | object | 否 | 记录各模块功能自动化行为模板, 对接job系统, 完成自定义操作; 针对不同云的不同操作模版参数需自定义针对大部分操作，仅需要前置动作或后置动作即可. 可自由扩展 |
| nodeGroups[].nodeTemplate.scaleOutExtraAddons.plugins | map<string, object> | 否 |  |
| nodeGroups[].nodeTemplate.scaleOutExtraAddons.plugins.{key}.link | string | 否 | bksops模板链接，用于发起标准运维事务远程调用 |
| nodeGroups[].nodeTemplate.scaleOutExtraAddons.plugins.{key}.params | map<string, string> | 否 |  |
| nodeGroups[].nodeTemplate.scaleOutExtraAddons.plugins.{key}.system | string | 否 | 插件系统，本插件为bksops |
| nodeGroups[].nodeTemplate.scaleOutExtraAddons.plugins.{key}.allowSkipWhenFailed | boolean | 否 | allowSkipWhenFailed插件执行失败时是否允许跳过, 默认不允许跳过 |
| nodeGroups[].nodeTemplate.scaleOutExtraAddons.preActions | string[] | 否 | 行为前置自动化模板列表，action在操作行为前置执行 |
| nodeGroups[].nodeTemplate.scaleOutExtraAddons.postActions | string[] | 否 | 行为后置自动化模板列表，action在操作行为后置执行 |
| nodeGroups[].nodeTemplate.allowSkipScaleInWhenFailed | boolean | 否 | 缩容失败时是否允许跳过流程, 默认不允许跳过 |
| nodeGroups[].nodeTemplate.allowSkipScaleOutWhenFailed | boolean | 否 | 扩容失败时是否允许跳过流程, 默认不允许跳过 |
| nodeGroups[].nodeGroupType | string | 否 | 节点池类型(normal/external)。普通弹性伸缩节点池和第三方弹性伸缩节点池, 即CVM节点或IDC节点 |
| nodeGroups[].launchTemplate | object | 否 |  |
| nodeGroups[].launchTemplate.CPU | integer | 否 | 机型CPU信息，与机型instanceType互斥，比instanceType优先级高 |
| nodeGroups[].launchTemplate.GPU | integer | 否 | 机型GPU信息，与机型instanceType互斥，比instanceType优先级高，可以会为0 |
| nodeGroups[].launchTemplate.Mem | integer | 否 | 机型Mem信息，与机型instanceType互斥，比instanceType优先级高 |
| nodeGroups[].launchTemplate.charge | object | 否 |  |
| nodeGroups[].launchTemplate.charge.period | integer | 否 | 购买实例的时长，单位：月。取值范围：1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 24, 36, 48, 60。 |
| nodeGroups[].launchTemplate.charge.renewFlag | string | 否 | 自动续费标识。取值范围：NOTIFY_AND_AUTO_RENEW：通知过期且自动续费; NOTIFY_AND_MANUAL_RENEW：通知过期不自动续费;DISABLE_NOTIFY_AND_MANUAL_RENEW：不通知过期不自动续费. 默认取值：NOTIFY_AND_MANUAL_RENEW。若该参数指定为NOTIFY_AND_AUTO_RENEW，在账户余额充足的情况下，实例到期后将按月自动续费。 |
| nodeGroups[].launchTemplate.keyPair | object | 否 |  |
| nodeGroups[].launchTemplate.keyPair.keyID | string | 否 | 密钥ID，必填字段 |
| nodeGroups[].launchTemplate.keyPair.keyPublic | string | 否 | key公钥信息(base64存储) |
| nodeGroups[].launchTemplate.keyPair.keySecret | string | 否 | key私钥信息(base64存储) |
| nodeGroups[].launchTemplate.selector | map<string, string> | 否 |  |
| nodeGroups[].launchTemplate.userData | string | 否 | 经过 Base64 编码后的自定义数据，最大长度不超过16KB。 |
| nodeGroups[].launchTemplate.dataDisks | object[] | 否 | 数据盘信息，无默认设置则不购买 |
| nodeGroups[].launchTemplate.dataDisks[].diskSize | string | 否 | 数据盘大小，10G起跳，默认为0，为0时不购买 |
| nodeGroups[].launchTemplate.dataDisks[].diskType | string | 否 | 数据盘类型，LOCAL_BASIC（默认）,LOCAL_SSD,CLOUD_BASE,CLOUD_SSD,CLOUD_PREMIUM(高性能云硬盘) |
| nodeGroups[].launchTemplate.imageInfo | object | 否 | ImageInfo 创建cvm实例的镜像信息 |
| nodeGroups[].launchTemplate.imageInfo.imageID | string | 否 | 镜像ID，必填字段 |
| nodeGroups[].launchTemplate.imageInfo.imageOs | string | 否 | 镜像系统 |
| nodeGroups[].launchTemplate.imageInfo.imageName | string | 否 | 镜像名 |
| nodeGroups[].launchTemplate.imageInfo.imageType | string | 否 | 镜像类型(PUBLIC_IMAGE/PRIVATE_IMAGE/MARKET_IMAGE/BCS_IMAGE) |
| nodeGroups[].launchTemplate.projectID | string | 否 | 项目标识（该配置中可能指蓝鲸项目等，非 BCS 项目时含义以实际业务为准）。BCS 场景下为 32 位十六进制字符串；与 projectCode 区别：projectID 为内部标识，projectCode 为人类可读的项目英文编码。 |
| nodeGroups[].launchTemplate.networkTag | string[] | 否 | 网络标记，标记代表应用于每个节点的防火墙规则 |
| nodeGroups[].launchTemplate.systemDisk | object | 否 | DataDisk 数据盘定义 |
| nodeGroups[].launchTemplate.systemDisk.diskSize | string | 否 | 数据盘大小，10G起跳，默认为0，为0时不购买 |
| nodeGroups[].launchTemplate.systemDisk.diskType | string | 否 | 数据盘类型，LOCAL_BASIC（默认）,LOCAL_SSD,CLOUD_BASE,CLOUD_SSD,CLOUD_PREMIUM(高性能云硬盘) |
| nodeGroups[].launchTemplate.instanceType | string | 否 | 机型信息字符串，若配置CPU和内存，该值不强制，默认自行向上就近匹配机型信息 |
| nodeGroups[].launchTemplate.internetAccess | object | 否 | InternetAccessible 公网带宽设置 |
| nodeGroups[].launchTemplate.internetAccess.publicIP | string | 否 | 公网ip地址 |
| nodeGroups[].launchTemplate.internetAccess.publicIPAssigned | boolean | 否 | 是否分配公网IP。默认为false。 |
| nodeGroups[].launchTemplate.internetAccess.publicAccessCidrs | string[] | 否 | 允许访问Kubernetes API Server的公网Ip cidr |
| nodeGroups[].launchTemplate.internetAccess.bandwidthPackageId | string | 否 | 共享带宽包ID |
| nodeGroups[].launchTemplate.internetAccess.internetChargeType | string | 否 | 网络计费类型。BANDWIDTH_PREPAID：预付费按带宽结算，TRAFFIC_POSTPAID_BY_HOUR：流量按小时后付费，BANDWIDTH_POSTPAID_BY_HOUR：带宽按小时后付费，BANDWIDTH_PACKAGE：带宽包用户 |
| nodeGroups[].launchTemplate.internetAccess.internetMaxBandwidth | string | 否 | 公网出带宽上限，单位：Mbps。默认值：0Mbps。 |
| nodeGroups[].launchTemplate.internetAccess.nodePublicIPPrefixID | string | 否 | 节点公网ip前缀ID |
| nodeGroups[].launchTemplate.isMonitorService | boolean | 否 | 新实例启动时的是否开启云监控, 选填 默认开启 |
| nodeGroups[].launchTemplate.securityGroupIDs | string[] | 否 | 新实例安全组关联的ID列表，如果不填写，BCS默认使用各云信息配置中预留的信息 |
| nodeGroups[].launchTemplate.initLoginPassword | string | 否 | 新实例初始设置password |
| nodeGroups[].launchTemplate.initLoginUsername | string | 否 | 新实例初始设置username |
| nodeGroups[].launchTemplate.isSecurityService | boolean | 否 | 新实例启动时的是否开启云安全, 选填 yunti默认关闭 |
| nodeGroups[].launchTemplate.instanceChargeType | string | 否 | 机型计费模型，POSTPAID_BY_HOUR按小时后付费，SPOTPAID竞价付费，PREPAID包年包月。如不设置，BCS暂时默认提供包年包月的类型 |
| nodeGroups[].launchTemplate.launchConfigureName | string | 否 | 配置模板名称 |
| nodeGroups[].launchTemplate.launchConfigurationID | string | 否 | 节点配置模板ID，自建ID或者云上ID |
| nodeGroups[].enableAutoscale | boolean | 否 | 是否开启弹性伸缩，默认false |
| nodeGroups[].cloudNodeGroupID | string | 否 | NodeGroup 在各个云上的 ID |
| clusterName | string | 是 | 集群名称 |
| clusterType | string | 是 | 集群类型, 例如[federation, single], federation表示为联邦集群，single表示独立集群，默认为single |
| description | string | 否 | 集群简要描述 |
| environment | string | 是 | 集群环境, 例如[prod, debug, stag] |
| extraAddons | map<string, object> | 否 |  |
| extraAddons.{key}.link | string | 否 | bksops模板链接，用于发起标准运维事务远程调用 |
| extraAddons.{key}.params | map<string, string> | 否 |  |
| extraAddons.{key}.system | string | 否 | 插件系统，本插件为bksops |
| extraAddons.{key}.allowSkipWhenFailed | boolean | 否 | allowSkipWhenFailed插件执行失败时是否允许跳过, 默认不允许跳过 |
| isExclusive | boolean | 是 | 是否为业务独占集群 |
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
| clusterIamRole | string | 否 | aws的iam role, 用于创建eks集群 |
| extraClusterID | string | 否 | 导入集群的额外集群ID标识信息,默认时空值(废弃) |
| nodeTemplateID | string | 否 | 创建集群上架节点时的节点模板 |
| onlyCreateInfo | boolean | 否 | 仅创建集群信息，不进行真实集群创建，默认为false |
| clusterCategory | string | 否 | 集群类别，主要用于区分该集群是否是自建、导入(builder/importer), 默认是自建 |
| isCommonCluster | boolean | 否 | 是否为公共集群,默认false(废弃) |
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
| systemReinstall | boolean | 否 | 是否重装master节点的系统，机器被托管情况下有效 |
| initLoginPassword | string | 否 | 重装master节点的系统时，初始化password，机器被托管情况下有效 |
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
| autoGenerateMasterNodes | boolean | 否 | 创建集群Master节点来源, 默认false表示使用已有节点; 为true时, 需要生成master instance |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cluster' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "clusterID": "",
  "clusterName": "",
  "provider": "",
  "region": "",
  "projectID": "",
  "businessID": "",
  "environment": "",
  "engineType": "",
  "isExclusive": false,
  "clusterType": "",
  "creator": ""
}'
```
