### 描述

检查云账号可用性

### 请求方法与路径

`POST /clustermanager/v1/clouds/{cloudID}/accounts/available`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| cloudID | path | string | 是 | 云 ID |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clouds/{cloudID}/accounts/available' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
