### Description

Get all variable values of a cluster

### Method and Path

`GET /bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/variables`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterID | path | string | Yes | Cluster ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/variables' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
