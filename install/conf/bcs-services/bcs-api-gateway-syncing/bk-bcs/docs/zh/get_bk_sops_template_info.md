### 描述

查询标准运维任务的模板列表

### 请求方法与路径

`GET /clustermanager/v1/bksops/business/{businessID}/templates/{templateID}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| businessID | path | string | 是 | 业务 ID |
| templateID | path | string | 是 | 模板 ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/bksops/business/{businessID}/templates/{templateID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
