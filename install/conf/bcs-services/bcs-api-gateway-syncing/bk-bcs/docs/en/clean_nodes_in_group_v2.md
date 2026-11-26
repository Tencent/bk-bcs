### Description

Recycle nodes in a node group, specifying the nodes to clean up with query parameters

Remove the nodes with the specified IP addresses from the node group and the cluster, and clean up and recycle them. This is an asynchronous API: a successful response only confirms that the cleanup task was created, not that node cleanup has finished. To check progress, use the returned Task.... Suitable for scenarios where an agent needs to perform write operations or modify resources. The required path parameters and request body must be provided. The result can be used to determine whether the operation succeeded.

### Method and Path

`DELETE /clustermanager/v2/nodegroup/{nodeGroupID}/groupnode`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | Yes | Node pool ID |
| clusterID | query | string | No | clusterID. Cluster ID |
| nodes | query | string | No | nodes. List of IPs to clean up and recycle, separated by ',' |
| operator | query | string | No | operator. Operator |

### Request Example

```sh
curl -X DELETE 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v2/nodegroup/{nodeGroupID}/groupnode' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
