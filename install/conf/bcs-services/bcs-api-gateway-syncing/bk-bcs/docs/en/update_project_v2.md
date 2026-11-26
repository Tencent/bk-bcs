### Description

Update a project

Update project information (v2). Suitable for scenarios that need to perform write operations or modify project resources. The project ID and request body must be provided. The result can be used to determine whether the operation succeeded.

### Method and Path

`PUT /bcsproject/v2/projects/{projectID}`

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
| managers | string | No | Project administrators |
| useBKRes | boolean | No | Whether to use the resource pool provided by BlueKing, mainly for resource billing, default false |
| isOffline | boolean | No | Whether the project is offline, default false |
| quotaAttr | object | No | Project attributes |
| quotaAttr.endTime | string | No | Supply end time in UTC |
| quotaAttr.startTime | string | No | Supply start time in UTC |
| quotaAttr.computeType | string | No | Compute type |
| quotaAttr.sourceBkBizIDs | string | No | List of business IDs that resources come from |
| quotaAttr.SourceBkBizNames | string | No | Name of the business that resources come from |
| quotaAttr.purchaseDurationType | string | No | Purchase period type |
| quotaAttr.purchaseDurationSettings | string | No | Purchase period configuration |
| businessID | string | No | Business ID in BlueKing CMDB bound to the project |
| annotations | map<string, string> | No |  |
| description | string | No | Brief description of the project |
| projectCode | string | No | Project code (English abbreviation), globally unique, no longer than 64 characters |
| quotaSharedEnabled | boolean | No | Whether to enable quota sharing |
| quotaSharedProjectList | object[] | No | Quota sharing configuration |
| quotaSharedProjectList[].projectID | string | No | Project ID |
| quotaSharedProjectList[].usageLimit | object | No | Project quota information |
| quotaSharedProjectList[].usageLimit.quotaNum | string | No | Quota amount (number of whole machines) |
| quotaSharedProjectList[].usedAmount | object | No | Project quota information |
| quotaSharedProjectList[].usedAmount.quotaNum | string | No | Quota amount (number of whole machines) |
| quotaSharedProjectList[].projectCode | string | No | Project code |
| quotaSharedProjectList[].projectName | string | No | Project name |
| quotaSharedProjectList[].shareStrategy | string | No | Sharing policy |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v2/projects/{projectID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "kind": "",
  "name": "",
  "labels": {},
  "managers": "",
  "useBKRes": false,
  "isOffline": false,
  "quotaAttr": {},
  "businessID": "",
  "annotations": {},
  "description": "",
  "projectCode": "",
  "quotaSharedEnabled": false,
  "quotaSharedProjectList": [
    {}
  ]
}'
```
