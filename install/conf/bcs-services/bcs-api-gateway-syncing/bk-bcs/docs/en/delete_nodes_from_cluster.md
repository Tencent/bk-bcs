### Description

Remove nodes from a cluster

Scale down cluster nodes by IP address. Both cloud and third-party nodes are supported.

### Method and Path

`DELETE /clustermanager/v1/cluster/{clusterID}/node`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| clusterID | path | string | Yes | Cluster ID |
| nodes | query | string | No | nodes. List of IPs to scale down, separated by ',' |
| deleteMode | query | string | No | deleteMode. Delete mode: RETAIN (remove from the cluster but keep the host), TERMINATE (only supports pay-as-you-go machines). Default RETAIN |
| isForce | query | boolean | No | isForce. Force deletion regardless of node state, for example a node that was just initialized or is NotReady |
| operator | query | string | No | operator. Operator |
| onlyDeleteInfo | query | boolean | No | onlyDeleteInfo. Default false. When true, only the information recorded by cluster-manager is deleted and no automated flow is triggered. |
| nodeTemplateID | query | string | No | nodeTemplateID. ID of the associated node template |
| nodeGroupID | query | string | No | nodeGroupID. The node pool ID is required when removing third-party nodes |
| isExternalNode | query | boolean | No | Whether it is a third-party node (IDC node). Must be set to true when removing third-party nodes, and nodeGroupID must be specified |

### Request Example

```sh
curl -X DELETE 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cluster/{clusterID}/node' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
