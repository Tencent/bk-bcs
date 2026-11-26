### Description

Real-time container log stream (SSE)

### Method and Path

`GET /monitor/api/projects/{projectId}/clusters/{clusterId}/namespaces/{namespace}/pods/{pod}/logs/stream`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectId | path | string | Yes | Project ID |
| clusterId | path | string | Yes | Cluster ID |
| namespace | path | string | Yes | Namespace |
| pod | path | string | Yes | Pod name |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/monitor/api/projects/{projectId}/clusters/{clusterId}/namespaces/{namespace}/pods/{pod}/logs/stream' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
