### Description

Remove cluster nodes in batches

Remove cluster nodes in batches (including nodes added or removed manually, CA nodes, third-party nodes, and so on).

### Method and Path

`DELETE /clustermanager/v1/clusters/{clusterID}/nodes/-/batch`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| clusterID | path | string | Yes | Cluster ID |
| nodeIPs | query | string | No | nodeIPs. List of IPs to scale down, separated by ',' |
| virtualNodeIDs | query | string | No | virtualNodeIDs. List of virtual nodes to scale down, separated by ',' |
| operator | query | string | No | operator. Operator |
| deleteMode | query | string | No | deleteMode. Delete mode: retain (remove the cluster node but keep the host), terminate (only supports pay-as-you-go machines). Default RETAIN |

### Request Example

```sh
curl -X DELETE 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clusters/{clusterID}/nodes/-/batch' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
