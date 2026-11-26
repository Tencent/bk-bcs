### Description

Get resource model details

### Method and Path

`GET /clustermanager/v1/resourceschema/{cloudID}/{name}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| cloudID | path | string | Yes | Cloud ID |
| name | path | string | Yes | Resource name |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/resourceschema/{cloudID}/{name}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
