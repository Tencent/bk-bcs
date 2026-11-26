### Description

Update the resource pool used by ClusterAutoscalingOption, mainly for self-developed clouds so the product remembers the resource pool the user used last time

### Method and Path

`PUT /clustermanager/v1/autoscalingoption/{clusterID}/providers/{provider}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| clusterID | path | string | Yes | Cluster ID |
| provider | path | string | Yes | Resource pool provider |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/autoscalingoption/{clusterID}/providers/{provider}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
