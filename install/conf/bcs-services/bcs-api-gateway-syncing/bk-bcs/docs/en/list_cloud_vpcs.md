### Description

List cloud provider VPCs (V1)

Query all available VPCs in the specified cloud provider region, including VPC ID and network configuration. Suitable for choosing a VPC for a new cluster or listing available network environments. The cloudID path parameter is required; region ID and account parameters are optional. Returns the list of VPCs, including vpcID, name, CIDR, and zone information.

### Method and Path

`GET /clustermanager/v1/clouds/{cloudID}/vpcs`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| cloudID | path | string | Yes | Cloud provider template ID, such as tencentCloud |
| region | query | string | No | Region information |
| accountID | query | string | No | Cloud account ID |
| vpcID | query | string | No | VPC ID |
| resourceGroupName | query | string | No | Resource group name |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clouds/{cloudID}/vpcs' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
