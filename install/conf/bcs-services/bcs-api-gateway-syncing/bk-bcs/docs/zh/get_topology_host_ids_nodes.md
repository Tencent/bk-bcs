### 描述

获取拓扑主机ID

### 请求方法与路径

`POST /clustermanager/v1/web/scope/{scopeType}/{scopeId}/topology/hostids/nodes`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| scopeType | path | string | 是 | 范围类型 |
| scopeId | path | string | 是 | 范围 ID |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/web/scope/{scopeType}/{scopeId}/topology/hostids/nodes' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
