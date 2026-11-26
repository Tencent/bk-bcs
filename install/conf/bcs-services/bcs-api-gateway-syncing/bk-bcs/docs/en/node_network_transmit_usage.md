### Description

Node network transmit rate

### Method and Path

`GET /monitor/api/metrics/projects/{projectCode}/clusters/{clusterId}/nodes/{node}/network_transmit`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterId | path | string | Yes | Cluster ID |
| node | path | string | Yes | Node name |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/monitor/api/metrics/projects/{projectCode}/clusters/{clusterId}/nodes/{node}/network_transmit' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
