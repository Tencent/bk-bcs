### 描述

节点内存装箱率

### 请求方法与路径

`GET /monitor/api/metrics/projects/{projectCode}/clusters/{clusterId}/nodes/{node}/memory_request_usage`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterId | path | string | 是 | 集群 ID |
| node | path | string | 是 | 节点名称 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/monitor/api/metrics/projects/{projectCode}/clusters/{clusterId}/nodes/{node}/memory_request_usage' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
