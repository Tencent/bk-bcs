### Description

Get task details

Query the complete execution details of the specified task, including the status, logs, and errors of each step. Suitable for finding out which step an asynchronous task (such as cluster creation) has reached or troubleshooting task failures. The taskID path parameter is required. Returns all steps of the task, including the name, status, start/end time, and error message of each step. (App-only)

### Method and Path

`GET /system/clustermanager/v1/task/{taskID}`

### Authentication

Only the app is verified; the user is not verified.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| taskID | path | string | Yes | Task ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/system/clustermanager/v1/task/{taskID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}'
```
