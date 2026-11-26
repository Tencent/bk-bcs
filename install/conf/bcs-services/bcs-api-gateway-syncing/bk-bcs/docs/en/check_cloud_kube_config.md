### Description

kubeConfig availability check

### Method and Path

`PUT /clustermanager/v1/projects/{projectID}/cloud/kubeConfig`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectID | path | string | Yes | Project ID |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/projects/{projectID}/cloud/kubeConfig' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
