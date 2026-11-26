### Description

List repositories

### Method and Path

`GET /helmmanager/v1/projects/{projectCode}/repos/{name}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| name | path | string | Yes | Target name (repository, chart, release, or cluster add-on, depending on the API path) |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/repos/{name}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

```json
{
    "code": 0,
    "message": "success",
    "result": true,
    "data": {
        "projectCode": "projecttest",
        "name": "projectrepo",
        "type": "HELM",
        "repoURL": "http://helm.dev.bkrepo.example.com/projecttest/projectrepo/",
        "username": "user",
        "password": "password",
        "createBy": "user",
        "updateBy": "user",
        "createTime": "2022-08-26 14:51:03 +0800 CST",
        "updateTime": "2022-08-26 14:53:25 +0800 CST",
        "displayName": "项目仓库",
        "public": false
    },
    "requestID": "1b38642f-32e1-4842-8f06-d1c7e076f05e"
}
```
