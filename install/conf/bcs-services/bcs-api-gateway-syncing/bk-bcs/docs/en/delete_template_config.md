### Description

Delete a template configuration

Delete a specific template configuration by configuration ID.

### Method and Path

`DELETE /clustermanager/v1/templateconfigs/{templateConfigID}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| templateConfigID | path | string | Yes | Template configuration ID |
| businessID | query | string | No | businessID. Business ID that the deleted template configuration belongs to |
| projectID | query | string | No | Unique BCS project identifier (32-character hexadecimal string, such as an MD5). The project that the deleted template configuration belongs to. Difference from projectCode: projectID is the internal identifier, while projectCode is the human-readable project code. |

### Request Example

```sh
curl -X DELETE 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/templateconfigs/{templateConfigID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
