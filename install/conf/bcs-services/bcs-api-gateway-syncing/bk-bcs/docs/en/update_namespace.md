### Description

Update a namespace

### Method and Path

`PUT /bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterID | path | string | Yes | Cluster ID |
| namespace | path | string | Yes | Namespace name |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| quota | object | No |  |
| quota.cpuLimits | string | No | limits.cpu |
| quota.cpuRequests | string | No | requests.cpu |
| quota.memoryLimits | string | No | limits.cpu |
| quota.memoryRequests | string | No | requests.memory |
| labels | object[] | No | Namespace labels |
| labels[].key | string | No | key |
| labels[].value | string | No | value |
| annotations | object[] | No | Namespace annotations |
| annotations[].key | string | No | key |
| annotations[].value | string | No | value |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "quota": {},
  "labels": [
    {}
  ],
  "annotations": [
    {}
  ]
}'
```
