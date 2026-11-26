### Description

Roll back a release

### Method and Path

`PUT /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/rollback`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterID | path | string | Yes | Cluster ID |
| namespace | path | string | Yes | Namespace name |
| name | path | string | Yes | Target name (repository, chart, release, or cluster add-on, depending on the API path) |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| revision | integer | No | Release revision to roll back to |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/rollback' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "revision": 0
}'
```

### Response Example

```json
{
    "code": 0,
    "message": "success",
    "result": true,
    "requestID": "a2a46e9a-9c4d-4547-8b40-82373ce0b9ff"
}
```
