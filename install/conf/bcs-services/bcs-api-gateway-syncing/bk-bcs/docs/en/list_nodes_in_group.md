### Description

List nodes in a node group

Query all nodes in the specified node group (NodeGroup), including node IP and current status. Suitable for finding out which node instances a node group actually contains. The nodeGroupID path parameter is required. Returns the list of nodes, including IP, status, and instance ID.

### Method and Path

`GET /clustermanager/v1/nodegroup/{nodeGroupID}/node`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | Yes | Node pool ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/nodegroup/{nodeGroupID}/node' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
