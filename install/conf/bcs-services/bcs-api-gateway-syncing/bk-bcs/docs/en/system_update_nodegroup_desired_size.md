### Description

Update DesiredSize

Update the DesiredSize node count in the autoscaling information of a NodeGroup, mainly to fix data inconsistencies. Suitable for scenarios where an agent needs to perform write operations or modify resources. The required path parameters and request body must be provided. The result can be used to determine whether the operation succeeded. (App-only)

### Method and Path

`POST /system/clustermanager/v1/nodegroup/{nodeGroupID}/desiredsize`

### Authentication

Only the app is verified; the user is not verified.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | Yes | Node pool ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| operator | string | No | Operator |
| desiredSize | integer | Yes | Update a nodeGroup |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/system/clustermanager/v1/nodegroup/{nodeGroupID}/desiredsize' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "desiredSize": 0
}'
```
