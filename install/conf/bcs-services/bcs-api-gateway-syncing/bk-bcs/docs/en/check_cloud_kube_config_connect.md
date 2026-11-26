### Description

Internal/external network access status of kubeConfig

### Method and Path

`GET /clustermanager/v1/projects/{projectID}/clouds/{cloudID}/clusters/{clusterID}/connect`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectID | path | string | Yes | Project ID |
| cloudID | path | string | Yes | Cloud ID |
| clusterID | path | string | Yes | Cluster ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/projects/{projectID}/clouds/{cloudID}/clusters/{clusterID}/connect' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
