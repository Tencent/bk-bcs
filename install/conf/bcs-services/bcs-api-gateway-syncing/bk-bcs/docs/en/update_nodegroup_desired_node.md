### Description

Update DesiredNode

Update DesiredNode in the autoscaling information of a NodeGroup. This causes the NodeGroup to bring in machines from the resource pool, initialize them, and add them to the cluster. The desiredNode set by this API can only be larger than the current size, not smaller; if you want to.... Suitable for scenarios where an agent needs to perform write operations or modify resources. The required path parameters and request body must be provided. The result can be used to determine whether the operation succeeded.

### Method and Path

`POST /clustermanager/v1/nodegroup/{nodeGroupID}/desirednode`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | Yes | Node pool ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| manual | boolean | No | Manual scale-up: data is not rolled back or cleaned up for manual scale-up by users; the specific steps are shown and users can retry |
| operator | string | Yes | Operator of the scale-up |
| desiredNode | integer | Yes | Desired number of NodeGroup nodes |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/nodegroup/{nodeGroupID}/desirednode' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "desiredNode": 0,
  "operator": ""
}'
```
