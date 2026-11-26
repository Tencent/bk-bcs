### Description

Update variable values of all namespaces in a project

### Method and Path

`PUT /bcsproject/v1/projects/{projectCode}/variables/{variableID}/namespace`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| variableID | path | string | Yes | Variable ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| data | object[] | No | Namespace variable value |
| data[].id | string | No | Variable ID |
| data[].key | string | No | Variable key |
| data[].name | string | No | Variable name |
| data[].scope | string | No | Variable scope |
| data[].value | string | No | Value of the variable |
| data[].clusterID | string | No | Cluster ID |
| data[].namespace | string | No | Namespace |
| data[].clusterName | string | No | Cluster name |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/variables/{variableID}/namespace' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "data": [
    {}
  ]
}'
```
