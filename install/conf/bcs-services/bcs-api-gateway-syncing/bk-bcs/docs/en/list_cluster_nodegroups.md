### Description

List node groups of a cluster

Query all node groups (NodeGroup) of the specified cluster, including the configuration and current replica count of each node group. Suitable for checking the node autoscaling configuration of a cluster or finding a specific node group. The clusterID path parameter is required. Returns the list of node groups, including name, minimum/maximum node count, current node count, and instance type.

### Method and Path

`GET /clustermanager/v1/clusters/{clusterID}/nodegroups`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| clusterID | path | string | Yes | Cluster ID |
| enableFilter | query | boolean | No | Whether to enable filtering |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clusters/{clusterID}/nodegroups' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
