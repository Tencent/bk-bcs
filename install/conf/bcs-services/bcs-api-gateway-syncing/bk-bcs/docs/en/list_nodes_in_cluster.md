### Description

List all nodes of a cluster

Query basic information about all nodes in the specified cluster, including node IP and status. Suitable for quickly enumerating the node IPs of a cluster or counting nodes. The clusterID path parameter is required; additional filter conditions are optional. Returns the IP, status, and zone of all nodes.

### Method and Path

`GET /clustermanager/v1/cluster/{clusterID}/node`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| clusterID | path | string | Yes | Cluster ID |
| region | query | string | No | Region information |
| vpcID | query | string | No | VPC ID |
| nodeGroupID | query | string | No | Node group ID |
| instanceType | query | string | No | Instance type information |
| status | query | string | No | Status filter |
| offset | query | integer | No | Pagination offset |
| limit | query | integer | No | Number of items per page |
| showPwd | query | boolean | No | Whether to show the password |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cluster/{clusterID}/node' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
