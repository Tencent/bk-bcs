### Description

Update a project

Update project information.

### Method and Path

`PUT /bcsproject/v1/projects/{projectID}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectID | path | string | Yes | Project ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| kind | string | No | Cluster type of the project, k8s or mesos; this field may be deprecated in the future |
| name | string | No | Project name, no longer than 64 characters |
| labels | map<string, string> | No |  |
| creator | string | No | Creator |
| updater | string | No | Updater |
| managers | string | No | Project administrators |
| useBKRes | boolean | No | Whether to use the resource pool provided by BlueKing, mainly for resource billing, default false |
| isOffline | boolean | No | Whether the project is offline, default false |
| businessID | string | No | Business ID in BlueKing CMDB bound to the project |
| annotations | map<string, string> | No |  |
| description | string | No | Brief description of the project |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "kind": "",
  "name": "",
  "labels": {},
  "creator": "",
  "updater": "",
  "managers": "",
  "useBKRes": false,
  "isOffline": false,
  "businessID": "",
  "annotations": {},
  "description": ""
}'
```
