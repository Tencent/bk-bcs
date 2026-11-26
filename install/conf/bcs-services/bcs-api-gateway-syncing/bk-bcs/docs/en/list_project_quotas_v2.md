### Description

List project resource quotas

### Method and Path

`GET /bcsproject/v2/projectQuotas/projects/{projectIDOrCode}/quotas`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectIDOrCode | path | string | Yes | Project ID or project code |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v2/projectQuotas/projects/{projectIDOrCode}/quotas' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
