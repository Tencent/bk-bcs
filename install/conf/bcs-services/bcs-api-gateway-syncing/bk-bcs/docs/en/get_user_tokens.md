### Description

List the user's BCS API tokens

### Method and Path

`GET /{version}/usermanager/v1/users/{username}/tokens`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| version | path | string | Yes | BCS API version, usually v4 |
| username | path | string | Yes | Username; only the tokens of the currently authenticated user can be queried |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/{version}/usermanager/v1/users/{username}/tokens' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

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
