### Description

Update a cluster add-on

### Method and Path

`PUT /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/addons/{name}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterID | path | string | Yes | Cluster ID |
| name | path | string | Yes | Target name (repository, chart, release, or cluster add-on, depending on the API path) |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| values | string | No | values |
| version | string | No | Add-on version |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/addons/{name}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "values": "",
  "version": ""
}'
```
