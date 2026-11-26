### Description

ITSM callback for deleting a shared cluster namespace (app-only)

### Method and Path

`POST /system/bcsproject/v1/projects/sharedclusters/namespaces/callback/delete`

### Authentication

Only the app is verified; the user is not verified.

### Request Parameters

None

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| title | string | No | ITSM ticket title |
| id | string | No | ITSM ticket ID |
| status | string | No | ITSM ticket status |
| approveResult | boolean | No | Ticket approval result |
| ticketUrl | string | No | ITSM ticket link |
| formData | object | No | ITSM ticket data |
| formData.title | string | No | ITSM ticket title |
| formData.projectCode | string | No | Project code |
| formData.clusterId | string | No | Cluster ID |
| formData.namespace | string | No | Namespace |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/system/bcsproject/v1/projects/sharedclusters/namespaces/callback/delete' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "title": "",
  "id": "",
  "status": "",
  "approveResult": false,
  "ticketUrl": "",
  "formData": {}
}'
```

### Response Example

```json
{
    "code": 0,
    "message": "success",
    "data": "",
    "requestID": "894f7249f43c4e5xxxx9207058045e8e",
    "result": true
}
```
