### Description

Query template files

### Method and Path

`GET /clusterresources/v1/projects/{project_code}/template/{template_space_id}/metadatas`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| project_code | path | string | Yes | Project code |
| template_space_id | path | string | Yes | Template folder ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{project_code}/template/{template_space_id}/metadatas' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

```json
{
  "code": 0,
  "message": "OK",
  "requestID": "30c78042-f7b2-4dc8-b66e-20049476e928",
  "data": [
    {
      "createAt": 1717500971,
      "creator": "xxx",
      "description": "",
      "draftContent": "",
      "draftEditFormat": "",
      "draftVersion": "",
      "id": "xxx",
      "isDraft": false,
      "name": "deployment-1.yaml",
      "projectCode": "testprojectli",
      "resourceType": [
        "Deployment"
      ],
      "tags": [],
      "templateSpace": "test_multi",
      "templateSpaceID": "",
      "updateAt": 1717501308,
      "updator": "xxx",
      "version": "v1",
      "versionID": "xxxx",
      "versionMode": 0
    },
    {
      "createAt": 1728526272,
      "creator": "xxxx",
      "description": "",
      "draftContent": "",
      "draftEditFormat": "yaml",
      "draftVersion": "",
      "id": "xxx",
      "isDraft": false,
      "name": "service-ip-test",
      "projectCode": "testprojectli",
      "resourceType": [
        "Service"
      ],
      "tags": [],
      "templateSpace": "test_multi",
      "templateSpaceID": "",
      "updateAt": 1728528940,
      "updator": "xxx",
      "version": "4.0.0",
      "versionID": "xxx",
      "versionMode": 0
    },
    {
      "createAt": 1728554385,
      "creator": "xxx",
      "description": "",
      "draftContent": "",
      "draftEditFormat": "",
      "draftVersion": "",
      "id": "xxx",
      "isDraft": false,
      "name": "svc-test-cl",
      "projectCode": "testprojectli",
      "resourceType": [
        "Service"
      ],
      "tags": [],
      "templateSpace": "test_multi",
      "templateSpaceID": "",
      "updateAt": 1728554414,
      "updator": "xxx",
      "version": "2.0.0",
      "versionID": "xxx",
      "versionMode": 0
    },
    {
      "createAt": 1717660977,
      "creator": "xxx",
      "description": "",
      "draftContent": "",
      "draftEditFormat": "",
      "draftVersion": "",
      "id": "xxx",
      "isDraft": false,
      "name": "template-1717660957",
      "projectCode": "testprojectli",
      "resourceType": [
        "ConfigMap"
      ],
      "tags": [],
      "templateSpace": "test_multi",
      "templateSpaceID": "",
      "updateAt": 1717665403,
      "updator": "xxx",
      "version": "3.0.0",
      "versionID": "xxx",
      "versionMode": 0
    },
    {
      "createAt": 1717664428,
      "creator": "xxx",
      "description": "",
      "draftContent": "",
      "draftEditFormat": "",
      "draftVersion": "",
      "id": "xxx",
      "isDraft": false,
      "name": "template-1717664416",
      "projectCode": "testprojectli",
      "resourceType": [
        "Deployment"
      ],
      "tags": [],
      "templateSpace": "test_multi",
      "templateSpaceID": "",
      "updateAt": 1717664428,
      "updator": "xxx",
      "version": "1.0.0",
      "versionID": "xxx",
      "versionMode": 0
    }
  ],
  "webAnnotations": null
}
```
