### Description

Update a variable

### Method and Path

`PUT /bcsproject/v1/projects/{projectCode}/variables/{variableID}`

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
| key | string | No | Variable key, unique within the project, no longer than 64 characters |
| desc | string | No | Variable description, within 100 characters |
| name | string | No | Variable name, no longer than 32 characters |
| scope | string | No | Variable scope, valid values: global, cluster, namespace |
| default | string | No | Default value of the variable |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/variables/{variableID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "key": "",
  "desc": "",
  "name": "example-name",
  "scope": "",
  "default": ""
}'
```
