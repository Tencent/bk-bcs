### Description

Get node group details

Query the complete configuration of a node group (NodeGroup) in the specified cluster, including the scaling policy and instance template. Suitable for checking the autoscaling parameters or instance configuration of a node group. The nodeGroupID path parameter is required. Returns the complete configuration of the node group, including the scaling policy, instance type, and current node list.

### Method and Path

`GET /clustermanager/v1/nodegroup/{nodeGroupID}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | Yes | Node pool ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/nodegroup/{nodeGroupID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
