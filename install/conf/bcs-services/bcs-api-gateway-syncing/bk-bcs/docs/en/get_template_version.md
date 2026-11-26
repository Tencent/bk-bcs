### Description

Get template file version details

### Method and Path

`POST /clusterresources/v1/projects/{project_code}/template/detail`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| project_code | path | string | Yes | Project code |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| templateSpace | string | Yes | Template folder name |
| templateName | string | Yes | Template file name |
| version | string | Yes | Template file version |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{project_code}/template/detail' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "templateSpace": "",
  "templateName": "",
  "version": ""
}'
```

### Response Example

```json
{
  "code": 0,
  "message": "OK",
  "requestID": "202d9cf7-20d2-4ba5-81c8-7d035ae9bd65",
  "data": {
    "content": "xxx",
    "createAt": 1718873051,
    "creator": "xxx",
    "description": "1",
    "draft": false,
    "editFormat": "yaml",
    "id": "6673ebdb1ccfc76b10630c86",
    "latest": false,
    "projectCode": "testprojectli",
    "templateName": "template-1718613671",
    "templateSpace": "boweiguan",
    "version": "7.0.0"
  },
  "webAnnotations": null
}
```
