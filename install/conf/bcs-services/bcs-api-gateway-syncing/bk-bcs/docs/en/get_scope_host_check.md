### Description

Get hosts by IP/IPv6/hostname and other information

### Method and Path

`POST /clustermanager/v1/web/scope/{scopeType}/{scopeId}/host/check`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| scopeType | path | string | Yes | Scope type |
| scopeId | path | string | Yes | Scope ID |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/web/scope/{scopeType}/{scopeId}/host/check' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
