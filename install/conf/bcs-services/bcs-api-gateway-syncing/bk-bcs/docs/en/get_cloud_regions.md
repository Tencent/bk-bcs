### Description

List cloud provider regions

Query all available regions of the specified cloud provider. Suitable for finding out which regions a cloud provider supports or choosing a region to deploy a cluster. The cloudID path parameter is required; authentication account parameters are optional. Returns the list of regions, including region ID, name, and supported zones.

### Method and Path

`GET /clustermanager/v1/clouds/{cloudID}/regions`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| cloudID | path | string | Yes | Cloud provider template ID, such as tencentCloud |
| accountID | query | string | No | Cloud account ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clouds/{cloudID}/regions' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
