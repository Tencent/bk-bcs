### Description

Cordon nodes

Set nodes to unschedulable.

### Method and Path

`PUT /clustermanager/v1/node/cordon`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

None

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| nodes | string[] | No | List of node names; use either this or the list of node internal IPs, and the list of node names takes priority |
| innerIPs | string[] | No | List of node internal IPs |
| clusterID | string | No | Update the clusterID that the node belongs to |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/node/cordon' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "nodes": [
    ""
  ],
  "innerIPs": [
    ""
  ],
  "clusterID": ""
}'
```
