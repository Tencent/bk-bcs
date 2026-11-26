### Description

Check project activity (app-only)

### Method and Path

`GET /system/bcsproject/v1/projects/{project_code}/active`

### Authentication

Only the app is verified; the user is not verified.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| project_code | path | string | Yes | Project code |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/system/bcsproject/v1/projects/{project_code}/active' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}'
```

### Response Example

```json
{
    "code": 0,
    "message": "success",
    "data": {
        "isActive": true
    },
    "requestID": "894f7249f43c4e5xxxx9207058045e8e"
}
```
