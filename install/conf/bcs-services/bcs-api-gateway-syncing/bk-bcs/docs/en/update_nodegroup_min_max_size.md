### Description

Update minSize/maxSize

Update the maximum and minimum limits in the autoscaling information of a NodeGroup, mainly to coordinate resources across multiple nodeGroups.

### Method and Path

`POST /clustermanager/v1/nodegroup/{nodeGroupID}/boundsize`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | Yes | Node pool ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| maxSize | integer | No | Update the autoscaling upper limit of a nodeGroup |
| minSize | integer | No | Update the autoscaling lower limit of a nodeGroup |
| operator | string | No | Operator |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/nodegroup/{nodeGroupID}/boundsize' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "maxSize": 0,
  "minSize": 0,
  "operator": ""
}'
```
