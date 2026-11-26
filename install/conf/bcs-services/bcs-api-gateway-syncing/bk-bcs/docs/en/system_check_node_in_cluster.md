### Description

Check whether nodes exist in BCS clusters

Check whether nodes exist in BCS clusters to prevent recycling nodes by mistake. (App-only)

### Method and Path

`POST /system/clustermanager/v1/node/available`

### Authentication

Only the app is verified; the user is not verified.

### Request Parameters

None

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| innerIPs | string[] | Yes | List of node internal IPs |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/system/clustermanager/v1/node/available' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "innerIPs": [
    ""
  ]
}'
```
