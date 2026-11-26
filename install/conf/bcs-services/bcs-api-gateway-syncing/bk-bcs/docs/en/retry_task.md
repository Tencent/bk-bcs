### Description

Retry a failed task

Retry a failed task. Only failed tasks can be retried, and execution starts from the current failed step.

### Method and Path

`PUT /clustermanager/v1/task/{taskID}/retry`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| taskID | path | string | Yes | Task ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| updater | string | Yes | User who retried the task |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/task/{taskID}/retry' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "updater": ""
}'
```
