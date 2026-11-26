### Description

Import variables from a file

### Method and Path

`POST /bcsproject/v1/projects/{projectCode}/variables/import`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/variables/import' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
