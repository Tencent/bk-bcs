### Description

Get cloud provider details

Query the complete configuration of the specified cloud provider (Cloud), including authentication configuration and region information. Suitable for checking the parameters of a cloud provider or verifying that it is configured correctly. The cloudID path parameter is required. Returns the complete configuration of the cloud provider, including provider, region, and authentication fields.

### Method and Path

`GET /clustermanager/v1/cloud/{cloudID}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| cloudID | path | string | Yes | Cloud provider template ID, such as tencentCloud |
| businessID | query | string | No | Business ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cloud/{cloudID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
