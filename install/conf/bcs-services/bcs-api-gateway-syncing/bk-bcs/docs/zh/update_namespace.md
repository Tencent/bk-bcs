### 描述

更新命名空间

### 请求方法与路径

`PUT /bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterID | path | string | 是 | 集群 ID |
| namespace | path | string | 是 | 命名空间名称 |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| quota | object | 否 |  |
| quota.cpuLimits | string | 否 | limits.cpu |
| quota.cpuRequests | string | 否 | requests.cpu |
| quota.memoryLimits | string | 否 | limits.cpu |
| quota.memoryRequests | string | 否 | requests.memory |
| labels | object[] | 否 | 命名空间标签 |
| labels[].key | string | 否 | key |
| labels[].value | string | 否 | value |
| annotations | object[] | 否 | 命名空间注解 |
| annotations[].key | string | 否 | key |
| annotations[].value | string | 否 | value |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "quota": {},
  "labels": [
    {}
  ],
  "annotations": [
    {}
  ]
}'
```
