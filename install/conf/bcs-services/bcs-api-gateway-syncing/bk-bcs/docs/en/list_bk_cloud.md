### Description

List cloud areas

### Method and Path

`GET /clustermanager/v1/nodeman/cloud`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

None

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/nodeman/cloud' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
