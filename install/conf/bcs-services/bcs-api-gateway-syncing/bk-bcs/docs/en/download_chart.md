### Description

Download a chart

### Method and Path

`GET /helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}/versions/{version}/download`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| repoName | path | string | Yes | Repository name |
| name | path | string | Yes | Resource name |
| version | path | string | Yes | Version |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}/versions/{version}/download' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
