### Description

Get template file variables

### Method and Path

`POST /clusterresources/v1/projects/{project_code}/template/variables`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| project_code | path | string | Yes | Project code |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| templateVersions | string[] | No | List of template file version IDs |
| clusterID | string | Yes | Cluster ID |
| namespace | string | Yes | Namespace |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{project_code}/template/variables' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "clusterID": "",
  "namespace": ""
}'
```

### Response Example

```json
{
  "code": 0,
  "message": "OK",
  "requestID": "9847f3f0-4b23-426a-bdbd-388672b0e17c",
  "data": {
    "vars": [
      {
        "key": "replicas",
        "readonly": false,
        "value": ""
      }
    ]
  },
  "webAnnotations": null
}
```
