### Description

Convert a node pool to a node template

Convert a node pool to node template details. (App-only)

### Method and Path

`POST /system/clustermanager/v1/nodegroup/{nodeGroupID}/template`

### Authentication

Only the app is verified; the user is not verified.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | Yes | Node pool ID |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/system/clustermanager/v1/nodegroup/{nodeGroupID}/template' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}'
```
