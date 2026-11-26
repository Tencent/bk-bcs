### Description

List nodes in a node group V2

Query detailed information about all nodes in the specified node group (NodeGroup) (V2, with more fields). Suitable for checking the detailed configuration and status of node instances in a node group. The nodeGroupID path parameter is required. Returns the list of nodes, including IP, status, instance type, and resource configuration.

### Method and Path

`GET /clustermanager/v2/nodegroup/{nodeGroupID}/node`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | Yes | Node pool ID |
| output | query | string | No | Output format |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v2/nodegroup/{nodeGroupID}/node' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
