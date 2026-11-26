### Description

Get the diff of custom resource revisions

### Method and Path

`GET /clusterresources/v1/projects/{projectID}/clusters/{clusterID}/crds/{CRDName}/custom_objects/{cobjName}/revisions/{revision}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectID | path | string | Yes | Project ID |
| clusterID | path | string | Yes | Cluster ID |
| CRDName | path | string | Yes | CRD name |
| cobjName | path | string | Yes | Custom resource name |
| revision | path | string | Yes | Version number |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{projectID}/clusters/{clusterID}/crds/{CRDName}/custom_objects/{cobjName}/revisions/{revision}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
