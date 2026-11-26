### Description

Get chart details

### Method and Path

`GET /helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| repoName | path | string | Yes | Helm repository name |
| name | path | string | Yes | Target name (repository, chart, release, or cluster add-on, depending on the API path) |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

```json
{
    "code": 0,
    "message": "success",
    "result": true,
    "data": {
        "projectID": "projecttest",
        "repository": "projecttest",
        "type": "HELM",
        "key": "helm://nginx",
        "name": "nginx",
        "latestVersion": "0.0.1",
        "latestAppVersion": "0.0.1",
        "latestDescription": "A Helm chart",
        "createBy": "admin",
        "updateBy": "admin",
        "createTime": "2022-11-16T18:00:06.996",
        "updateTime": "2022-11-18T16:05:33.78",
        "projectCode": "projecttest",
        "icon": ""
    },
    "requestID": "653c7755-e40d-42ae-ba25-93aef823cf65"
}
```
