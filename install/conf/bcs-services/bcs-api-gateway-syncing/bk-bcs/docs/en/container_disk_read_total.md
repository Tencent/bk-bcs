### Description

Container disk read volume

### Method and Path

`GET /monitor/api/metrics/projects/{projectCode}/clusters/{clusterId}/namespaces/{namespace}/pods/{pod}/containers/{container}/disk_read_total`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterId | path | string | Yes | Cluster ID |
| namespace | path | string | Yes | Namespace |
| pod | path | string | Yes | Pod name |
| container | path | string | Yes | Container name |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/monitor/api/metrics/projects/{projectCode}/clusters/{clusterId}/namespaces/{namespace}/pods/{pod}/containers/{container}/disk_read_total' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
