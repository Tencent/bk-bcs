### 描述

删除用户 token

### 请求方法与路径

`DELETE /usermanager/v1/tokens/{token}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| token | path | string | 是 | BCS API token |

### 调用示例

```sh
curl -X DELETE 'http://bkapi.example.com/api/bk-bcs/prod/usermanager/v1/tokens/{token}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
