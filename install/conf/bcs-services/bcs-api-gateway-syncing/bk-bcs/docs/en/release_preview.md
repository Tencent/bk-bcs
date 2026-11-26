### Description

Preview the release YAML for install, upgrade, or rollback

### Method and Path

`POST /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/preview`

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
| revision | integer | No | When 0, compares the current rendering result with the latest deployed version; otherwise compares the latest version with the specified version |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/preview' \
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
  "revision": 0
}'
```

### Response Example

```json
{
  "code": 0,
  "message": "success",
  "result": true,
  "data": {
    "newContents": {
      "additionalProp1": {
        "name": "string",
        "path": "string",
        "content": "string"
      },
      "additionalProp2": {
        "name": "string",
        "path": "string",
        "content": "string"
      },
      "additionalProp3": {
        "name": "string",
        "path": "string",
        "content": "string"
      }
    },
    "oldContents": {
      "additionalProp1": {
        "name": "string",
        "path": "string",
        "content": "string"
      },
      "additionalProp2": {
        "name": "string",
        "path": "string",
        "content": "string"
      },
      "additionalProp3": {
        "name": "string",
        "path": "string",
        "content": "string"
      }
    },
    "newContent": "string",
    "oldContent": "string"
  },
  "requestID": "42250a62-ae9c-4b1a-9dc7-b310cd96b5f9"
}
```
