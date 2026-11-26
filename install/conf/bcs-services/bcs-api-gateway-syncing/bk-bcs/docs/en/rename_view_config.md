### Description

Rename a view

### Method and Path

`PUT /clusterresources/v1/projects/{projectCode}/view_configs/{id}/rename`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| id | path | string | Yes | ID |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{projectCode}/view_configs/{id}/rename' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
