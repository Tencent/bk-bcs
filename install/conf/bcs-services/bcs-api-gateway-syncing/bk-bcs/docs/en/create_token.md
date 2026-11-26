### Description

Create a user token

### Method and Path

`POST /usermanager/v1/tokens`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

None

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/usermanager/v1/tokens' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
