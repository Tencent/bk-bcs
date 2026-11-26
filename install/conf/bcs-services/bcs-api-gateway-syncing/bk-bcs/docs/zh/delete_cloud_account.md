### 描述

删除Cloud 账号信息

### 请求方法与路径

`DELETE /clustermanager/v1/clouds/{cloudID}/accounts/{accountID}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| cloudID | path | string | 是 | 云 ID |
| accountID | path | string | 是 | 云账号 ID |

### 调用示例

```sh
curl -X DELETE 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clouds/{cloudID}/accounts/{accountID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
