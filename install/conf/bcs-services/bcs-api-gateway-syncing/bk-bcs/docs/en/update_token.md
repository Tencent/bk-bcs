### Description

Update a user token

### Method and Path

`PUT /usermanager/v1/tokens/{token}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| token | path | string | Yes | BCS API token |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/usermanager/v1/tokens/{token}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
