### Description

List log storage clusters

### Method and Path

`GET /monitor/api/projects/{projectId}/clusters/{clusterId}/log_collector/storages/cluster_groups`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectId | path | string | Yes | Project ID |
| clusterId | path | string | Yes | Cluster ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/monitor/api/projects/{projectId}/clusters/{clusterId}/log_collector/storages/cluster_groups' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
