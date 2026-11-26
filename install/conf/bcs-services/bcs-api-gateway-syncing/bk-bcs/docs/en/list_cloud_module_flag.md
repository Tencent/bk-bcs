### Description

Get cloud add-on parameters

### Method and Path

`GET /clustermanager/v1/clouds/{cloudID}/versions/{version}/modules/{moduleID}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| cloudID | path | string | Yes | Cloud ID |
| version | path | string | Yes | Version |
| moduleID | path | string | Yes | Add-on ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clouds/{cloudID}/versions/{version}/modules/{moduleID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
