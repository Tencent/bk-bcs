### Description

Create a variable

### Method and Path

`POST /bcsproject/v1/projects/{projectCode}/variables`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| key | string | Yes | Variable key, unique within the project, no longer than 64 characters |
| desc | string | No | Variable description, within 100 characters |
| name | string | Yes | Variable name, no longer than 32 characters |
| scope | string | No | Variable scope, valid values: global, cluster, namespace |
| default | string | No | Default value of the variable |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/variables' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "name": "example-name",
  "key": ""
}'
```
