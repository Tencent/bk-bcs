### Description

List native resources of the specified group and version across multiple clusters

### Method and Path

`POST /clusterresources/v1/projects/{projectCode}/multi_cluster_resources/fetch/custom_resources`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{projectCode}/multi_cluster_resources/fetch/custom_resources' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
