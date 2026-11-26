### Description

Query time series data over a time range (app-only)

### Method and Path

`POST /system/v4/monitor/query/api/v1/query_range`

### Authentication

Only the app is verified; the user is not verified.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| X-Tenant-Project-Code | header | string | Yes | Get the code of the project it belongs to |
| X-Operator | header | string | No | Operator; backend identity authentication and project permission checks still apply |
| query | query | string | Yes | PromQL expression; the label selector must include cluster_id |
| start | query | string | Yes | Start time of the range query, RFC3339 or Unix timestamp in seconds |
| end | query | string | Yes | End time of the range query, RFC3339 or Unix timestamp in seconds |
| step | query | string | Yes | Query step, such as 30s or a number of seconds |
| timeout | query | string | No | Query timeout, such as 30s |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/system/v4/monitor/query/api/v1/query_range?query={query}&start={start}&end={end}&step={step}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}' \
  -H 'X-Tenant-Project-Code: {X-Tenant-Project-Code}'
```
