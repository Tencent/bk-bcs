### Description

Get template file details

### Method and Path

`GET /clusterresources/v1/projects/{project_code}/template_metadatas/{id}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| project_code | path | string | Yes | Project code |
| id | path | string | Yes | Template file metadata ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{project_code}/template_metadatas/{id}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

```json
{
  "code": 0,
  "message": "OK",
  "requestID": "34f78db7-cf02-4b47-a28d-0b199d252c86",
  "data": {
    "createAt": 1717500971,
    "creator": "xxx",
    "description": "",
    "draftContent": "",
    "draftEditFormat": "",
    "draftVersion": "",
    "id": "xxxx",
    "isDraft": false,
    "name": "deployment-1.yaml",
    "projectCode": "testprojectli",
    "resourceType": [
      "Deployment"
    ],
    "tags": [],
    "templateSpace": "test_multi",
    "templateSpaceID": "xxxx",
    "updateAt": 1717501308,
    "updator": "xxx",
    "version": "v1",
    "versionID": "xxx",
    "versionMode": 0
  },
  "webAnnotations": null
}
```
