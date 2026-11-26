### Description

List cloud providers

Query all cloud providers (Cloud) configured on the platform, with optional filtering by cloud provider ID, name, and so on. Suitable for finding out which cloud providers the platform supports or looking up a specific cloud provider configuration. The query conditions can be used alone or combined; all cloud providers are returned when all conditions are empty. Returns the list of cloud providers, including cloudID, name, provider type, and configuration.

### Method and Path

`GET /clustermanager/v1/cloud`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| cloudID | query | string | No | Cloud type ID |
| name | query | string | No | Name, used for filtering |
| editable | query | boolean | No | Whether it is editable |
| creator | query | string | No | Creator |
| updater | query | string | No | Updater |
| cloudProvider | query | string | No | Cloud provider implementation type, such as qcloud/aws/blueking |
| businessID | query | string | No | Business ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cloud' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
