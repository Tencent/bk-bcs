### Description

Roll back a StatefulSet revision

### Method and Path

`PUT /clusterresources/v1/projects/{projectID}/clusters/{clusterID}/namespaces/{namespace}/workloads/statefulsets/{name}/rollout/{revision}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectID | path | string | Yes | Project ID |
| clusterID | path | string | Yes | Cluster ID |
| namespace | path | string | Yes | Namespace |
| name | path | string | Yes | Resource name |
| revision | path | string | Yes | Version number |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{projectID}/clusters/{clusterID}/namespaces/{namespace}/workloads/statefulsets/{name}/rollout/{revision}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
