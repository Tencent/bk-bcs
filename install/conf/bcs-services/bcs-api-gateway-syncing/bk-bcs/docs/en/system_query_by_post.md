### Description

Query the latest time series data (app-only)

### Method and Path

`POST /system/v4/monitor/query/api/v1/query`

### Authentication

Only the app is verified; the user is not verified.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| X-Tenant-Project-Code | header | string | Yes | Get the code of the project it belongs to |
| X-Operator | header | string | No | Operator; backend identity authentication and project permission checks still apply |
| query | query | string | Yes | PromQL expression; the label selector must include cluster_id |
| time | query | string | No | Query time, RFC3339 or Unix timestamp in seconds, defaults to the current time |
| timeout | query | string | No | Query timeout, such as 30s |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/system/v4/monitor/query/api/v1/query?query={query}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}' \
  -H 'X-Tenant-Project-Code: {X-Tenant-Project-Code}'
```
