### Description

Update quota

Update the quota of a virtual cluster. (App-only)

### Method and Path

`PUT /system/clustermanager/v1/vcluster/{clusterID}/quota`

### Authentication

Only the app is verified; the user is not verified.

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
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/system/clustermanager/v1/vcluster/{clusterID}/quota' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "quota": {}
}'
```
