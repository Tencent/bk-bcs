### 描述

更新项目节点模版信息

更新节点模版信息。

### 请求方法与路径

`PUT /clustermanager/v1/projects/{projectID}/nodetemplates/{nodeTemplateID}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectID | path | string | 是 | 项目 ID |
| nodeTemplateID | path | string | 是 | 节点模板 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| desc | string | 否 | 节点模板描述信息 |
| name | string | 否 | 节点模板名称 |
| labels | map<string, string> | 否 |  |
| module | object | 否 | ModuleInfo 业务模块信息,主要涉及到节点模块转移 |
| module.scaleInBizID | string | 否 | 缩容节点CC业务ID, 默认是集群所属业务ID |
| module.scaleOutBizID | string | 否 | 扩容节点CC业务ID, 默认是集群所属业务ID |
| module.scaleInModuleID | string | 否 | CC模块ID,CA缩容节点转移模块 |
| module.scaleOutModuleID | string | 否 | CC模块ID,CA扩容节点转移模块 |
| module.scaleInModuleName | string | 否 | CC模块名称,CA缩容节点转移模块 |
| module.scaleOutModuleName | string | 否 | CC模块名称,CA扩容节点转移模块 |
| nodeOS | string | 否 | 节点模版OS |
| taints | object[] | 否 | 新实例初始化taints信息 |
| taints[].key | string | 否 | 污点 Key |
| taints[].value | string | 否 | 污点 Value |
| taints[].effect | string | 否 | 污点效果，(NoSchedule, PreferNoSchedule, NoExecute) |
| gpuArgs | object | 否 |  |
| gpuArgs.cuda | object | 否 |  |
| gpuArgs.cuda.name | string | 否 | 节点模版镜像信息 |
| gpuArgs.cuda.version | string | 否 | 节点模版镜像信息 |
| gpuArgs.cudnn | object | 否 |  |
| gpuArgs.cudnn.name | string | 否 | cuDNN的名字 |
| gpuArgs.cudnn.devName | string | 否 | cuDNN的Dev名字 |
| gpuArgs.cudnn.docName | string | 否 | cuDNN的Doc名字 |
| gpuArgs.cudnn.version | string | 否 | cuDNN的版本 |
| gpuArgs.driver | object | 否 |  |
| gpuArgs.driver.name | string | 否 | 节点模版镜像信息 |
| gpuArgs.driver.version | string | 否 | 节点模版镜像信息 |
| gpuArgs.migEnable | boolean | 否 | 是否启用MIG特性 |
| gpuArgs.customDriver | object | 否 |  |
| gpuArgs.customDriver.address | string | 否 | 自定义GPU驱动地址链接 |
| runtime | object | 否 |  |
| runtime.runtimeVersion | string | 否 | 运行时版本 |
| runtime.containerRuntime | string | 否 | 容器运行时 |
| updater | string | 是 | 更新者 |
| dataDisks | object[] | 否 | 数据盘信息，无默认设置则不购买. 多盘数据盘挂载信息：新建节点时请确保购买CVM的参数传递了购买多个数据盘的信息该参数主要是针对自动生产机器且设置多数据盘场景 |
| dataDisks[].diskSize | string | 否 | 数据盘大小，10G起跳，默认为0，为0时不购买 |
| dataDisks[].diskType | string | 否 | 数据盘类型，LOCAL_BASIC（默认）,LOCAL_SSD,CLOUD_BASE,CLOUD_SSD,CLOUD_PREMIUM(高性能云硬盘) |
| dataDisks[].fileSystem | string | 否 | 文件系统(ext3/ext4/xfs) |
| dataDisks[].mountTarget | string | 否 | 挂载目录 |
| dataDisks[].diskPartition | string | 否 | 挂载设备名或分区名，当且仅当添加已有节点时需要 |
| dataDisks[].autoFormatAndMount | boolean | 否 | 是否自动化格式盘并挂载 |
| extraArgs | map<string, string> | 否 |  |
| extraInfo | object | 否 |  |
| extraInfo.values | map<string, string> | 否 |  |
| imageInfo | object | 否 | ImageInfo 创建cvm实例的镜像信息 |
| imageInfo.imageID | string | 否 | 镜像ID，必填字段 |
| imageInfo.imageOs | string | 否 | 镜像系统 |
| imageInfo.imageName | string | 否 | 镜像名 |
| imageInfo.imageType | string | 否 | 镜像类型(PUBLIC_IMAGE/PRIVATE_IMAGE/MARKET_IMAGE/BCS_IMAGE) |
| userScript | string | 否 | base64编码的用户脚本，k8s组件运行后执行，需要保证脚本的可重入和重试逻辑。如果要求节点需要在进行初始化完成后才可加入调度可配合 unschedulable 参数使用, 在 userScript 最后初始化完成后, 添加 kubectl uncordon nodename --kubeconfig=/root/.kube/config 命令使节点加入调度 |
| annotations | object | 否 |  |
| annotations.values | map<string, string> | 否 |  |
| mountTarget | string | 否 | 节点数据盘挂载点, 默认不挂载数据盘。已格式化的 ext3，ext4，xfs 文件系统的数据盘将直接挂载其他文件系统或未格式化的数据盘将自动格式化为ext4 (tlinux系统格式化成xfs)并挂载。无数据盘或有多块数据盘的云主机此设置不生效。BCS默认/data |
| unSchedulable | integer | 否 | 设置加入的节点是否参与调度，默认值0表示参与调度，非0表示不参与调度(加入节点时可覆盖参数) |
| dockerGraphPath | string | 否 | 节点运行时为docker时设置信息数据目录，BCS默认设置/data/bcs/service/docker |
| ScaleInPreScript | string | 否 | 缩容节点后置脚本, base64编码的用户脚本. |
| ScaleInPostScript | string | 否 | 缩容节点后置脚本, base64编码的用户脚本. |
| preStartUserScript | string | 否 | base64 编码的用户脚本，在初始化节点之前执行，注意目前只对添加已有节点生效 |
| scaleInExtraAddons | object | 否 | 记录各模块功能自动化行为模板, 对接job系统, 完成自定义操作; 针对不同云的不同操作模版参数需自定义针对大部分操作，仅需要前置动作或后置动作即可. 可自由扩展 |
| scaleInExtraAddons.plugins | map<string, object> | 否 |  |
| scaleInExtraAddons.plugins.{key}.link | string | 否 | bksops模板链接，用于发起标准运维事务远程调用 |
| scaleInExtraAddons.plugins.{key}.params | map<string, string> | 否 |  |
| scaleInExtraAddons.plugins.{key}.system | string | 否 | 插件系统，本插件为bksops |
| scaleInExtraAddons.plugins.{key}.allowSkipWhenFailed | boolean | 否 | allowSkipWhenFailed插件执行失败时是否允许跳过, 默认不允许跳过 |
| scaleInExtraAddons.preActions | string[] | 否 | 行为前置自动化模板列表，action在操作行为前置执行 |
| scaleInExtraAddons.postActions | string[] | 否 | 行为后置自动化模板列表，action在操作行为后置执行 |
| scaleOutExtraAddons | object | 否 | 记录各模块功能自动化行为模板, 对接job系统, 完成自定义操作; 针对不同云的不同操作模版参数需自定义针对大部分操作，仅需要前置动作或后置动作即可. 可自由扩展 |
| scaleOutExtraAddons.plugins | map<string, object> | 否 |  |
| scaleOutExtraAddons.plugins.{key}.link | string | 否 | bksops模板链接，用于发起标准运维事务远程调用 |
| scaleOutExtraAddons.plugins.{key}.params | map<string, string> | 否 |  |
| scaleOutExtraAddons.plugins.{key}.system | string | 否 | 插件系统，本插件为bksops |
| scaleOutExtraAddons.plugins.{key}.allowSkipWhenFailed | boolean | 否 | allowSkipWhenFailed插件执行失败时是否允许跳过, 默认不允许跳过 |
| scaleOutExtraAddons.preActions | string[] | 否 | 行为前置自动化模板列表，action在操作行为前置执行 |
| scaleOutExtraAddons.postActions | string[] | 否 | 行为后置自动化模板列表，action在操作行为后置执行 |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/projects/{projectID}/nodetemplates/{nodeTemplateID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "updater": ""
}'
```
