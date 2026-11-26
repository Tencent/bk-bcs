### Description

List node details of a cluster

Query detailed information about all nodes in the specified cluster, including node IP, status, labels, and node group. Suitable for understanding the node topology of a cluster or filtering nodes by node group. The clusterID path parameter is required; additional filter conditions are optional. Returns the list of nodes, including IP, status, node group, and labels.

### Method and Path

`GET /clustermanager/v1/clusters/{clusterID}/nodes`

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
| innerIP | query | string | No | Node internal IP |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clusters/{clusterID}/nodes' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
