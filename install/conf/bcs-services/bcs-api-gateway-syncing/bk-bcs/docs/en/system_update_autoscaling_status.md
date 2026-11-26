### Description

Enable or disable cluster autoscaling (app-only)

### Method and Path

`PUT /system/clustermanager/v1/autoscalingoption/{clusterID}/status`

### Authentication

Only the app is verified; the user is not verified.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| clusterID | path | string | Yes | Cluster ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| enable | boolean | No | Whether to enable cluster scaling |
| updater | string | No | Updater |
| provider | string | No | Cloud provider that it belongs to |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/system/clustermanager/v1/autoscalingoption/{clusterID}/status' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "enable": false,
  "updater": "",
  "provider": ""
}'
```
