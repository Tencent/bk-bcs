### Description

Delete a ServiceMonitor

### Method and Path

`DELETE /monitor/api/metrics/projects/{projectCode}/clusters/{clusterId}/namespaces/{namespace}/service_monitors/{name}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterId | path | string | Yes | Cluster ID |
| namespace | path | string | Yes | Namespace |
| name | path | string | Yes | Resource name |

### Request Example

```sh
curl -X DELETE 'http://bkapi.example.com/api/bk-bcs/prod/monitor/api/metrics/projects/{projectCode}/clusters/{clusterId}/namespaces/{namespace}/service_monitors/{name}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
