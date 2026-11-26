### Description

Query labels (app-only)

### Method and Path

`POST /system/v4/monitor/query/api/v1/labels`

### Authentication

Only the app is verified; the user is not verified.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| X-Tenant-Project-Code | header | string | Yes | Get the code of the project it belongs to |
| X-Operator | header | string | No | Operator; backend identity authentication and project permission checks still apply |
| start | query | string | No | Start time, RFC3339 or Unix timestamp in seconds |
| end | query | string | No | End time, RFC3339 or Unix timestamp in seconds |
| match[] | query | string[] | No | Time series selector, can be specified multiple times, such as '{cluster_id="BCS-K8S-00000"}' |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/system/v4/monitor/query/api/v1/labels' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}' \
  -H 'X-Tenant-Project-Code: {X-Tenant-Project-Code}'
```
