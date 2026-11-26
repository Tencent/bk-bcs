### 描述

创建模板配置

创建新的模板配置，需要提供完整的配置信息。

### 请求方法与路径

`POST /clustermanager/v1/templateconfigs`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

无

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| provider | string | 是 | 云服务商类型，如：aws/azure/gcp |
| clusterID | string | 否 | 集群ID |
| projectID | string | 是 | BCS 项目唯一标识，32 位十六进制字符串（如 MD5）。与 projectCode 区别：projectID 为 API 内部标识，projectCode 为人类可读的项目英文编码。 |
| businessID | string | 是 | 业务ID |
| configType | string | 是 | 模板配置类型，如：cloud/cluster/nodegroup |
| cloudTemplateConfig | object | 否 | 云模板配置信息 |
| cloudTemplateConfig.taskTimeTemplateConfig | object | 否 | 任务时间配置信息 |
| cloudTemplateConfig.taskTimeTemplateConfig.timeoutConfig | object[] | 否 | 任务步骤超时时间配置 |
| cloudTemplateConfig.taskTimeTemplateConfig.timeoutConfig[].timeout | integer | 否 | 超时时间，单位为分钟 |
| cloudTemplateConfig.taskTimeTemplateConfig.timeoutConfig[].stepName | string | 否 | 步骤名 |
| cloudTemplateConfig.cloudNetworkTemplateConfig | object | 否 | 云模板网络配置信息 |
| cloudTemplateConfig.cloudNetworkTemplateConfig.cidrSteps | object[] | 否 | cidr自动扩容步长设置(随环境变量配置而变化) |
| cloudTemplateConfig.cloudNetworkTemplateConfig.cidrSteps[].env | string | 否 |  |
| cloudTemplateConfig.cloudNetworkTemplateConfig.cidrSteps[].step | integer | 否 |  |
| cloudTemplateConfig.cloudNetworkTemplateConfig.serviceSteps | integer[] | 否 | service数量扩容步长设置 |
| cloudTemplateConfig.cloudNetworkTemplateConfig.perNodePodNum | integer[] | 否 | 单节点pod数量配置 |
| cloudTemplateConfig.cloudNetworkTemplateConfig.underlaySteps | integer[] | 否 | underlay网络模式下用户手动分配子网的步长 |
| cloudTemplateConfig.cloudNetworkTemplateConfig.underlayAutoSteps | integer[] | 否 | underlay网络模式下自动分配子网的步长 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/templateconfigs' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "businessID": "",
  "projectID": "",
  "provider": "",
  "configType": ""
}'
```
