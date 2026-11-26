### 描述

按操作查询用户权限

### 请求方法与路径

`POST /usermanager/v1/iam/user_perms/actions/{action_id}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| action_id | path | string | 是 | 权限中心操作 ID |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/usermanager/v1/iam/user_perms/actions/{action_id}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
