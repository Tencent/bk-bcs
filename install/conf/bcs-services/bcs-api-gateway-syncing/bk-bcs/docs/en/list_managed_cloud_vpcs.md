### Description

List cloud VPCs

Filter the cloud VPCs registered in cluster-manager by cloud provider, region, VPC ID, network type, and business ID. Empty conditions are ignored; all records are returned when all conditions are empty. There are no path parameters; all filter conditions are passed as query parameters.

### Method and Path

`GET /clustermanager/v1/cloudvpc`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| cloudID | query | string | No | Cloud type ID |
| region | query | string | No | Region information |
| vpcID | query | string | No | VPC ID |
| networkType | query | string | No | Network type |
| businessID | query | string | No | Business ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cloudvpc' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
