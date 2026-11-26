### Description

Update node taints

### Method and Path

`PUT /clustermanager/v1/node/taints`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

None

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| nodes | object[] | No | List of nodes |
| nodes[].taints | object[] | No | Node taints |
| nodes[].taints[].key | string | No | Taint key |
| nodes[].taints[].value | string | No | Taint value |
| nodes[].taints[].effect | string | No | Taint effect (NoSchedule, PreferNoSchedule, NoExecute) |
| nodes[].nodeName | string | No | Node name |
| clusterID | string | No | Update the clusterID that the node belongs to |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/node/taints' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "nodes": [
    {}
  ],
  "clusterID": ""
}'
```
