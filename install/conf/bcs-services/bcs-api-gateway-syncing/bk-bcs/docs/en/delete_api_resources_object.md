### Description

Delete an API resources object

### Method and Path

`DELETE /clusterresources/v1/projects/{projectCode}/clusters/{clusterID}/res_object/{resName}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterID | path | string | Yes | Cluster ID |
| resName | path | string | Yes | Resource name |

### Request Example

```sh
curl -X DELETE 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{projectCode}/clusters/{clusterID}/res_object/{resName}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
