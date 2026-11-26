### Description

Check whether nodes exist in BCS clusters

Check whether nodes exist in BCS clusters to prevent recycling nodes by mistake.

### Method and Path

`POST /clustermanager/v1/node/available`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

None

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| innerIPs | string[] | Yes | List of node internal IPs |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/node/available' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "innerIPs": [
    ""
  ]
}'
```
