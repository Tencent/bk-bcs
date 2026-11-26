### Description

Migrate pods off a node by draining the pods on it

Migrate the pods on a node.

### Method and Path

`POST /clustermanager/v1/node/drain`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

None

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| force | boolean | No |  |
| nodes | string[] | No | List of node names; use either this or the list of node internal IPs, and the list of node names takes priority |
| dryRun | boolean | No |  |
| timeout | integer | No |  |
| innerIPs | string[] | No | List of node internal IPs; use either this or the list of node names, and the list of node names takes priority |
| operator | string | No |  |
| selector | string | No |  |
| clusterID | string | No | clusterID of the node that pods are migrated to |
| podSelector | string | No |  |
| deleteLocalData | boolean | No |  |
| disableEviction | boolean | No |  |
| gracePeriodSeconds | integer | No |  |
| ignoreAllDaemonSets | boolean | No |  |
| skipWaitForDeleteTimeoutSeconds | integer | No |  |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/node/drain' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "force": false,
  "nodes": [
    ""
  ],
  "dryRun": false,
  "timeout": 0,
  "innerIPs": [
    ""
  ],
  "operator": "",
  "selector": "",
  "clusterID": "",
  "podSelector": "",
  "deleteLocalData": false,
  "disableEviction": false,
  "gracePeriodSeconds": 0,
  "ignoreAllDaemonSets": false,
  "skipWaitForDeleteTimeoutSeconds": 0
}'
```
