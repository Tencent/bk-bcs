### Description

Query user permissions by action

### Method and Path

`POST /usermanager/v1/iam/user_perms/actions/{action_id}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| action_id | path | string | Yes | IAM permission center action ID |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/usermanager/v1/iam/user_perms/actions/{action_id}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
