### 描述

创建用户 token

### 请求方法与路径

`POST /usermanager/v1/tokens`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

无

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/usermanager/v1/tokens' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
