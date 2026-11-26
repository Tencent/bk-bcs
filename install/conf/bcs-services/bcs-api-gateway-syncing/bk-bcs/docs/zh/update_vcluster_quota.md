### 描述

更新配额

更新虚拟集群配额。

### 请求方法与路径

`PUT /clustermanager/v1/vcluster/{clusterID}/quota`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| clusterID | path | string | 是 | 集群 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| quota | object | 是 |  |
| quota.cpuLimits | string | 否 |  |
| quota.cpuRequests | string | 否 |  |
| quota.memoryLimits | string | 否 |  |
| quota.serviceLimits | string | 否 |  |
| quota.memoryRequests | string | 否 |  |
| updater | string | 否 | 操作人员名称 |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/vcluster/{clusterID}/quota' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "quota": {}
}'
```
