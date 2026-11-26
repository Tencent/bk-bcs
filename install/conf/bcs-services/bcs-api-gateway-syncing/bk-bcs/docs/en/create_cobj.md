### Description

Create a custom resource

### Method and Path

`POST /clusterresources/v1/projects/{projectID}/clusters/{clusterID}/crds/{CRDName}/custom_objects`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectID | path | string | Yes | Project ID |
| clusterID | path | string | Yes | Cluster ID |
| CRDName | path | string | Yes | CRD name |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{projectID}/clusters/{clusterID}/crds/{CRDName}/custom_objects' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
