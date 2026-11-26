### 描述

创建命名空间

### 请求方法与路径

`POST /bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterID | path | string | 是 | 集群 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| name | string | 是 | 命名空间名称，最长 63 字符，使用小写字母、数字和连字符 |
| quota | object | 否 | 命名空间配额 |
| quota.cpuRequests | string | 否 | requests.cpu |
| quota.memoryRequests | string | 否 | requests.memory |
| quota.cpuLimits | string | 否 | limits.cpu |
| quota.memoryLimits | string | 否 | limits.memory |
| labels | object[] | 否 | 命名空间标签 |
| labels[].key | string | 否 |  |
| labels[].value | string | 否 |  |
| annotations | object[] | 否 | 命名空间注解 |
| annotations[].key | string | 否 |  |
| annotations[].value | string | 否 |  |
| variables | object[] | 否 | 命名空间变量列表 |
| variables[].id | string | 否 | 变量 ID |
| variables[].key | string | 否 | 变量 key |
| variables[].name | string | 否 | 变量名称 |
| variables[].clusterID | string | 否 | 集群 ID |
| variables[].clusterName | string | 否 | 集群名称 |
| variables[].namespace | string | 否 | 命名空间 |
| variables[].value | string | 否 | 变量值 |
| variables[].scope | string | 否 | 变量作用域 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "name": ""
}'
```

### 响应示例

```json
{
    "code": 0,
    "message": "success",
    "data": null,
    "requestID": "226ab8605c534cbc88ed021c36d5e256",
    "web_annotations": null
}
```
