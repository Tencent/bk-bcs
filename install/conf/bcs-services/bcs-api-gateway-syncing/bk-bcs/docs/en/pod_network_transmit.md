### Description

Pod network transmit rate

### Method and Path

`POST /monitor/api/metrics/projects/{projectCode}/clusters/{clusterId}/namespaces/{namespace}/pods/network_transmit`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterId | path | string | Yes | Cluster ID |
| namespace | path | string | Yes | Namespace |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/monitor/api/metrics/projects/{projectCode}/clusters/{clusterId}/namespaces/{namespace}/pods/network_transmit' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
