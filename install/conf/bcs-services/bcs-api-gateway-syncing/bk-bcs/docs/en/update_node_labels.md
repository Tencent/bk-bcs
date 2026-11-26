### Description

Update node labels

### Method and Path

`PUT /clustermanager/v1/node/labels`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

None

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| nodes | object[] | No | List of nodes |
| nodes[].labels | map<string, string> | No |  |
| nodes[].nodeName | string | No | Node name |
| clusterID | string | No | Update the clusterID that the node belongs to |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/node/labels' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "nodes": [
    {}
  ],
  "clusterID": ""
}'
```
