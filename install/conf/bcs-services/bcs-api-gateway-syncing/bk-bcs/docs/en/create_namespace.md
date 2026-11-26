### Description

Create a namespace

### Method and Path

`POST /bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces`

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
| name | string | Yes | Namespace name, at most 63 characters, using lowercase letters, digits, and hyphens |
| quota | object | No | Namespace quota |
| quota.cpuRequests | string | No | requests.cpu |
| quota.memoryRequests | string | No | requests.memory |
| quota.cpuLimits | string | No | limits.cpu |
| quota.memoryLimits | string | No | limits.memory |
| labels | object[] | No | Namespace labels |
| labels[].key | string | No |  |
| labels[].value | string | No |  |
| annotations | object[] | No | Namespace annotations |
| annotations[].key | string | No |  |
| annotations[].value | string | No |  |
| variables | object[] | No | List of namespace variables |
| variables[].id | string | No | Variable ID |
| variables[].key | string | No | Variable key |
| variables[].name | string | No | Variable name |
| variables[].clusterID | string | No | Cluster ID |
| variables[].clusterName | string | No | Cluster name |
| variables[].namespace | string | No | Namespace |
| variables[].value | string | No | Variable value |
| variables[].scope | string | No | Variable scope |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "name": ""
}'
```

### Response Example

```json
{
    "code": 0,
    "message": "success",
    "data": null,
    "requestID": "226ab8605c534cbc88ed021c36d5e256",
    "web_annotations": null
}
```
