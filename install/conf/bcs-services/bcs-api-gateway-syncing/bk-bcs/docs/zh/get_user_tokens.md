### 描述

查询用户的 BCS API token 列表

### 请求方法与路径

`GET /{version}/usermanager/v1/users/{username}/tokens`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| version | path | string | 是 | BCS API 版本，通常为 v4 |
| username | path | string | 是 | 用户名，仅允许查询当前认证用户自己的 token |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/{version}/usermanager/v1/users/{username}/tokens' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### 响应示例

```json
{
    "result": true,
    "code": 0,
    "message": "success",
    "data": [
        {
            "token": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
            "status": 1,
            "expired_at": "2027-01-01T00:00:00+08:00"
        }
    ]
}
```
