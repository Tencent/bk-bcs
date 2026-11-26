### 描述

查询项目配额使用情况

### 请求方法与路径

`GET /bcsproject/v1/projectQuotas/projects/{projectIDOrCode}/quotas/statistics`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectIDOrCode | path | string | 是 | 项目 ID 或英文名 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projectQuotas/projects/{projectIDOrCode}/quotas/statistics' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
