### Description

Create a project

Create project information.

### Method and Path

`POST /bcsproject/v1/projects`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

None

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| BGID | string | No | Business group ID, reserved field, default 0 |
| kind | string | No | Cluster type of the project, k8s or mesos |
| name | string | Yes | Project name, no longer than 64 characters |
| BGName | string | No | Business group name, reserved field, default empty |
| deptID | string | No | Department ID, reserved field, default 0 |
| labels | map<string, string> | No |  |
| creator | string | No | Project creator |
| centerID | string | No | Center ID, reserved field, default 0 |
| deptName | string | No | Department name, reserved field, default empty |
| isSecret | boolean | No | Whether it is a confidential project, default false |
| useBKRes | boolean | No | Whether to use the resource pool provided by BlueKing, mainly for resource billing, default false |
| isOffline | boolean | No | Whether the project is offline, default false |
| projectID | string | No | Project ID, globally unique, a 32-character string generated automatically |
| businessID | string | No | Business ID in BlueKing CMDB bound to the project |
| centerName | string | No | Center name, reserved field, default empty |
| createTime | string | No | Creation time |
| deployType | integer | No | Business deployment type, reserved field, 1: physical machine deployment, 2: container deployment |
| annotations | map<string, string> | No |  |
| description | string | No | Project description, preferably within 100 characters |
| projectCode | string | Yes | Project code (English abbreviation), globally unique, no longer than 64 characters |
| projectType | integer | No | Project type, reserved field, default 0, valid values 1: mobile game, 2: PC game, 3: web game, 4: platform product, 5: support product |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "name": "",
  "projectCode": ""
}'
```
