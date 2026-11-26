### Description

Delete a view configuration

### Method and Path

`DELETE /clusterresources/v1/projects/{projectCode}/view_configs/{id}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| id | path | string | Yes | ID |

### Request Example

```sh
curl -X DELETE 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{projectCode}/view_configs/{id}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
