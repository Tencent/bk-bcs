### Description

Add nodes to a cluster

Add nodes to a cluster by IP (cloud CVM nodes and IDC third-party nodes). This triggers the related automated flow.

### Method and Path

`POST /clustermanager/v2/cluster/{clusterID}/node`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| clusterID | path | string | Yes | Cluster ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| login | object | No |  |
| login.keyPair | object | No |  |
| login.keyPair.keyID | string | No | Secret ID, required |
| login.keyPair.keyPublic | string | No | Public key information (stored in base64) |
| login.keyPair.keySecret | string | No | Private key information (stored in base64) |
| login.initLoginPassword | string | No | Initial password of new instances; generated automatically if not set |
| login.initLoginUsername | string | No | Initial username of new instances |
| nodes | string[] | Yes | IP addresses of the cluster nodes to scale up |
| advance | object | No |  |
| advance.nodeOs | string | No | A custom node image can be set when adding nodes; the cluster image is reused if not set |
| advance.isGPUNode | boolean | No | Whether it is a GPU node |
| operator | string | No | Operator |
| nodeGroupID | string | No | If the scaled-up nodes need to join a NodeGroup, specify the associated ID |
| isExternalNode | boolean | No | Must be set to true when adding third-party nodes, and nodeGroupID must be specified |
| nodeTemplateID | string | No | ID of the associated node template |
| onlyCreateInfo | boolean | No | Only record the node information, default false. When only recording node information, the node information is queried through the cloud provider of the cluster and set to RUNNING. |
| initLoginPassword | string | No | Initial password for reinstallation, can be empty |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v2/cluster/{clusterID}/node' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "nodes": [
    ""
  ]
}'
```
