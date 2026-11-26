### Description

Enable or disable cluster autoscaling

### Method and Path

`PUT /clustermanager/v1/autoscalingoption/{clusterID}/status`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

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
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/autoscalingoption/{clusterID}/status' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "enable": false,
  "updater": "",
  "provider": ""
}'
```
