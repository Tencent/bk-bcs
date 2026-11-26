### Description

Get BCS activity logs

### Method and Path

`GET /v4/usermanager/v3/projects/{project_code}/activity_logs`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| project_code | path | string | Yes | Project code |
| resource_type | query | string | No | Filter by resource type |
| activity_type | query | string | No | Filter by operation type |
| status | query | string | No | Filter by operation status |
| start_time | query | integer | No | Start time, Unix timestamp in seconds |
| end_time | query | integer | No | End time, Unix timestamp in seconds |
| limit | query | integer | No | Maximum number of records to return, default 10 |
| offset | query | integer | No | Pagination offset |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/v4/usermanager/v3/projects/{project_code}/activity_logs' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

```json
{
    "code": 0,
    "message": "success",
    "data": {
        "count": 1,
        "results": [
            {
                "id": "1",
                "username": "admin",
                "project_code": "testproject",
                "resourceType": "cluster",
                "resourceName": "test-cluster",
                "activity_type": "update",
                "action": "create",
                "source_ip": "1.1.1.1",
                "status": "success",
                "created_at": "2024-01-01T00:00:00Z"
            }
        ]
    },
    "requestID": "894f7249f43c4e5xxxx9207058045e8e"
}
```
