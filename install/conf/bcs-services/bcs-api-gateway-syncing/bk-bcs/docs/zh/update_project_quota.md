### 描述

更新项目资源quota

更新项目quota信息

### 请求方法与路径

`PUT /bcsproject/v1/projectQuotas/{quotaId}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| quotaId | path | string | 是 | 项目配额 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| name | string | 否 | 项目中文名称, 长度不能超过64字符 |
| quota | object | 否 |  |
| quota.cpu | object | 否 |  |
| quota.cpu.attributes | map<string, string> | 否 |  |
| quota.cpu.deviceType | string | 否 |  |
| quota.cpu.deviceQuota | string | 否 |  |
| quota.cpu.deviceQuotaUsed | string | 否 |  |
| quota.gpu | object | 否 |  |
| quota.gpu.attributes | map<string, string> | 否 |  |
| quota.gpu.deviceType | string | 否 |  |
| quota.gpu.deviceQuota | string | 否 |  |
| quota.gpu.deviceQuotaUsed | string | 否 |  |
| quota.mem | object | 否 |  |
| quota.mem.attributes | map<string, string> | 否 |  |
| quota.mem.deviceType | string | 否 |  |
| quota.mem.deviceQuota | string | 否 |  |
| quota.mem.deviceQuotaUsed | string | 否 |  |
| quota.zoneResources | object | 否 | InstanceTypeConfig 整机资源配置 |
| quota.zoneResources.cpu | integer | 否 | 机型cpu信息，与机型instanceType互斥，比instanceType优先级高 |
| quota.zoneResources.gpu | integer | 否 | 机型gpu信息，与机型instanceType互斥，比instanceType优先级高，可以会为0 |
| quota.zoneResources.mem | integer | 否 | 机型mem信息，与机型instanceType互斥，比instanceType优先级高 |
| quota.zoneResources.region | string | 否 | 地域 |
| quota.zoneResources.zoneId | string | 否 | 可用区Id |
| quota.zoneResources.quotaNum | integer | 否 | 机型申请的配额 |
| quota.zoneResources.zoneName | string | 否 | 可用区名称 |
| quota.zoneResources.dataDisks | object[] | 否 | 数据盘信息，无默认设置则不购买 |
| quota.zoneResources.dataDisks[].diskSize | string | 否 | 数据盘大小，10G起跳，默认为0，为0时不购买 |
| quota.zoneResources.dataDisks[].diskType | string | 否 | 数据盘类型，LOCAL_BASIC（默认）,LOCAL_SSD,CLOUD_BASE,CLOUD_SSD,CLOUD_PREMIUM(高性能云硬盘) |
| quota.zoneResources.quotaUsed | integer | 否 | 机型已使用的配额 |
| quota.zoneResources.systemDisk | object | 否 | DataDisk 数据盘定义 |
| quota.zoneResources.systemDisk.diskSize | string | 否 | 数据盘大小，10G起跳，默认为0，为0时不购买 |
| quota.zoneResources.systemDisk.diskType | string | 否 | 数据盘类型，LOCAL_BASIC（默认）,LOCAL_SSD,CLOUD_BASE,CLOUD_SSD,CLOUD_PREMIUM(高性能云硬盘) |
| quota.zoneResources.instanceType | string | 否 | 机型 |
| labels | map<string, string> | 否 |  |
| updater | string | 否 | 更新者 |
| quotaAttr | object | 否 | 项目属性 |
| quotaAttr.endTime | string | 否 | 截止供应时间 UTC格式：2024-01-31 23:59:59 |
| quotaAttr.startTime | string | 否 | 开始供应时间 UTC格式：2024-01-25 23:59:59 |
| quotaAttr.computeType | string | 否 | 计算类型，计算类型 [General 通算, Intelligent智算] |
| quotaAttr.sourceBkBizIDs | string | 否 | 资源来源业务ID列表，资源来源 [all]不限业务; [100148]可使用100148业务 [1068, 100148]资源可来源于多个业务 |
| quotaAttr.SourceBkBizNames | string | 否 | 资源来源业务名称 |
| quotaAttr.purchaseDurationType | string | 否 | 购买时长类型，【once一次性、periodic周期性】 目前对于整机额度来说仅支持一次性购买 |
| quotaAttr.purchaseDurationSettings | string | 否 | 购买时长配置, 可能存在不限制时长 |
| annotations | map<string, string> | 否 |  |
| quotaSharedEnabled | boolean | 否 | 是否启用额度共享 |
| quotaSharedProjectList | object[] | 否 | 额度共享配置 |
| quotaSharedProjectList[].status | string | 否 | 共享状态，[active生效中, expired已过期, suspended已暂停] |
| quotaSharedProjectList[].projectID | string | 否 | 项目ID |
| quotaSharedProjectList[].usageLimit | object | 否 | 项目配额信息(支持不同类型) |
| quotaSharedProjectList[].usageLimit.quotaNum | string | 否 | 配额数量（整机数量） |
| quotaSharedProjectList[].usedAmount | object | 否 | 项目配额信息(支持不同类型) |
| quotaSharedProjectList[].usedAmount.quotaNum | string | 否 | 配额数量（整机数量） |
| quotaSharedProjectList[].projectCode | string | 否 | 项目Code |
| quotaSharedProjectList[].projectName | string | 否 | 项目名称 |
| quotaSharedProjectList[].shareEndTime | string | 否 | 共享结束时间 |
| quotaSharedProjectList[].shareStrategy | string | 否 | 共享策略 [elastic弹性共享模式, rigid刚性共享模式] |
| quotaSharedProjectList[].shareStartTime | string | 否 | 共享开始时间 |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projectQuotas/{quotaId}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "name": "example-name",
  "quota": {},
  "labels": {},
  "updater": "2024-01-01T00:00:00Z",
  "quotaAttr": {},
  "annotations": {},
  "quotaSharedEnabled": false,
  "quotaSharedProjectList": [
    {}
  ]
}'
```
