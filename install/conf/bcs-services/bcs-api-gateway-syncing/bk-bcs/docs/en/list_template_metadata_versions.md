### Description

Get template files and versions by template folder ID

### Method and Path

`GET /clusterresources/v1/projects/{projectCode}/template/{templateSpaceID}/metadata/versions`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| templateSpaceID | path | string | Yes | Template file folder ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{projectCode}/template/{templateSpaceID}/metadata/versions' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
