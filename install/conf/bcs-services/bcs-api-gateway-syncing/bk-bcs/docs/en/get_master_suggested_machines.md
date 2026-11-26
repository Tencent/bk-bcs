### Description

List node instance types

### Method and Path

`GET /clustermanager/v1/clouds/{cloudID}/regions/{region}/clusterlevels/{level}/instancetypes`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| cloudID | path | string | Yes | Cloud ID |
| region | path | string | Yes | Region |
| level | path | string | Yes | Cluster specification |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clouds/{cloudID}/regions/{region}/clusterlevels/{level}/instancetypes' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
