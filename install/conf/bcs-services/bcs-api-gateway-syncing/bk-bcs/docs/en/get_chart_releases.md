### Description

Get releases associated with a chart

### Method and Path

`POST /helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}/releases`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| repoName | path | string | Yes | Helm repository name |
| name | path | string | Yes | Target name (repository, chart, release, or cluster add-on, depending on the API path) |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| versions | string[] | No | Chart version; releases of all versions are returned if not specified |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}/releases' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "versions": [
    ""
  ]
}'
```
