### Description

Check risks before draining pods on a node

Check risks before draining the pods on a node.

### Method and Path

`POST /clustermanager/v1/node/drain/check`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

None

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| force | boolean | No |  |
| nodes | string[] | No | List of node names; use either this or the list of node internal IPs, and the list of node names takes priority |
| innerIPs | string[] | No | List of node internal IPs; use either this or the list of node names, and the list of node names takes priority |
| selector | string | No |  |
| clusterID | string | No | clusterID of the node that pods are migrated to |
| podSelector | string | No |  |
| deleteLocalData | boolean | No |  |
| disableEviction | boolean | No |  |
| gracePeriodSeconds | integer | No |  |
| ignoreAllDaemonSets | boolean | No |  |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/node/drain/check' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "force": false,
  "nodes": [
    ""
  ],
  "innerIPs": [
    ""
  ],
  "selector": "",
  "clusterID": "",
  "podSelector": "",
  "deleteLocalData": false,
  "disableEviction": false,
  "gracePeriodSeconds": 0,
  "ignoreAllDaemonSets": false
}'
```
