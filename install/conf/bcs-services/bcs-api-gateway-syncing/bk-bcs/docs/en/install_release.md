### Description

Install a release

### Method and Path

`POST /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}`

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
| repository | string | No | Repository that the chart belongs to |
| chart | string | No | Chart name |
| version | string | No | Chart version |
| values | string[] | No | Contents of values files; later files take higher priority |
| args | string[] | No | Extra Helm arguments |
| valueFile | string | No | Values files used in the last update |
| operator | string | No | Operator |
| env | string | No | Environment |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "repository": "",
  "chart": "",
  "version": "",
  "values": [
    ""
  ],
  "args": [
    ""
  ],
  "valueFile": "",
  "operator": "",
  "env": ""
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
