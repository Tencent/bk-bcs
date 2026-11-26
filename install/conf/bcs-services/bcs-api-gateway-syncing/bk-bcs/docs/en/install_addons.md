### Description

Install a cluster add-on

### Method and Path

`POST /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/addons`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterID | path | string | Yes | Cluster ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| name | string | No | Add-on name |
| values | string | No | values |
| version | string | No | Add-on version |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/addons' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "name": "",
  "values": "",
  "version": ""
}'
```
