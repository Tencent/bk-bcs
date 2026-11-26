### Description

Update quota

Update the quota of a virtual cluster.

### Method and Path

`PUT /clustermanager/v1/vcluster/{clusterID}/quota`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| clusterID | path | string | Yes | Cluster ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| quota | object | Yes |  |
| quota.cpuLimits | string | No |  |
| quota.cpuRequests | string | No |  |
| quota.memoryLimits | string | No |  |
| quota.serviceLimits | string | No |  |
| quota.memoryRequests | string | No |  |
| updater | string | No | Operator name |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/vcluster/{clusterID}/quota' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "quota": {}
}'
```
