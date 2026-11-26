### Description

Get ConfigMaps associated with a pod

### Method and Path

`GET /clusterresources/v1/projects/{projectID}/clusters/{clusterID}/namespaces/{namespace}/workloads/pods/{name}/configmaps`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectID | path | string | Yes | Project ID |
| clusterID | path | string | Yes | Cluster ID |
| namespace | path | string | Yes | Namespace |
| name | path | string | Yes | Resource name |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{projectID}/clusters/{clusterID}/namespaces/{namespace}/workloads/pods/{name}/configmaps' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
