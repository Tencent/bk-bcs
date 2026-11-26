### 描述

Pod CPU limit 使用率

### 请求方法与路径

`POST /monitor/api/metrics/projects/{projectCode}/clusters/{clusterId}/namespaces/{namespace}/pods/cpu_limit_usage`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterId | path | string | 是 | 集群 ID |
| namespace | path | string | 是 | 命名空间 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/monitor/api/metrics/projects/{projectCode}/clusters/{clusterId}/namespaces/{namespace}/pods/cpu_limit_usage' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
