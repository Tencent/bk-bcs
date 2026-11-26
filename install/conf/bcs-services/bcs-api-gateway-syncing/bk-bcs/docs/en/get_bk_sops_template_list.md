### Description

List Standard Operations (SOPS) task templates

### Method and Path

`GET /clustermanager/v1/bksops/business/{businessID}/templates`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| businessID | path | string | Yes | Business ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/bksops/business/{businessID}/templates' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
