### 描述

缩容项目资源quota

缩容项目quota

### 请求方法与路径

`PUT /bcsproject/v1/projectQuotas/{quotaId}/scaledown`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| quotaId | path | string | 是 | 项目配额 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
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
| updater | string | 否 | 操作人 |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projectQuotas/{quotaId}/scaledown' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "quota": {},
  "updater": "2024-01-01T00:00:00Z"
}'
```
