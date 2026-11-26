### Description

Skip the current failed task

Skip a failed task. Skipping only affects the current failed task and execution continues from the next step; skipping is not recommended when tasks depend on each other. Suitable for scenarios where an agent needs to perform write operations or modify resources. The required path parameters and request body must be provided. The result can be used to determine whether the operation succeeded.

### Method and Path

`PUT /clustermanager/v1/task/{taskID}/skip`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| taskID | path | string | Yes | Task ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| updater | string | Yes | User who skipped the task |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/task/{taskID}/skip' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "updater": ""
}'
```
