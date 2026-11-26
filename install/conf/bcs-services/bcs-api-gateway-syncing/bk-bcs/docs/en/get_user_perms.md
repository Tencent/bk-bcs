### Description

Query user permissions

### Method and Path

`POST /usermanager/v1/iam/user_perms`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

None

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/usermanager/v1/iam/user_perms' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
