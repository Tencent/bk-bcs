### Description

Get project details (app-only)

### Method and Path

`GET /system/bcsproject/v1/projects/{projectIDOrCode}`

### Authentication

Only the app is verified; the user is not verified.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectIDOrCode | path | string | Yes | Project ID or project code |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/system/bcsproject/v1/projects/{projectIDOrCode}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}'
```

### Response Example

```json
{
    "code": 0,
    "message": "success",
    "data": {
        "createTime": "2006-01-02T15:04:05Z",
        "updateTime": "2006-01-02T15:04:05Z",
        "creator": "testuser",
        "updater": "testuser",
        "managers": "testuser",
        "projectID": "1xxx3xxx5xxx4xxx8xxx1xxx2xxxexxx",
        "name": "testproject",
        "projectCode": "testproject",
        "useBKRes": false,
        "description": "test",
        "isOffline": false,
        "kind": "k8s",
        "businessID": "100000",
        "businessName": "xxxxx"
    },
    "requestID": "894f7249f43c4e5xxxx9207058045e8e",
    "webAnnotations": {
        "perms": null
    }
}
```
