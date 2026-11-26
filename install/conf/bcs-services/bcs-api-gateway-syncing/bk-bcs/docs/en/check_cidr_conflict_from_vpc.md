### Description

CIDR conflict check in the cloud VPC

### Method and Path

`GET /clustermanager/v1/clouds/{cloudID}/vpcs/{vpcId}/cidrconflict`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| cloudID | path | string | Yes | Cloud ID |
| vpcId | path | string | Yes | VPC ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clouds/{cloudID}/vpcs/{vpcId}/cidrconflict' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
