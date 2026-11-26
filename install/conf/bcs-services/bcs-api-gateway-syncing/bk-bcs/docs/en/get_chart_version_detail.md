### Description

Get chart version details

### Method and Path

`GET /helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}/versions/{version}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| repoName | path | string | Yes | Helm repository name |
| name | path | string | Yes | Target name (repository, chart, release, or cluster add-on, depending on the API path) |
| version | path | string | Yes | Chart version |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}/versions/{version}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

```json
{
    "code": 0,
    "message": "success",
    "result": true,
    "data": {
        "name": "nginx",
        "version": "0.0.1",
        "readme": "nginx/README.md",
        "valuesFile": [
            "nginx/values.yaml"
        ],
        "contents": {
            "nginx/Chart.yaml": {
                "name": "Chart.yaml",
                "path": "nginx/Chart.yaml",
                "content": "apiVersion: v2\nappVersion: 0.0.11\ndescription: A Helm chart\nname: nginx\ntype: application\nversion: 0.0.1\n"
            },
            "nginx/README.md": {
                "name": "README.md",
                "path": "nginx/README.md",
                "content": ""
            },
            "nginx/values.yaml": {
                "name": "values.yaml",
                "path": "nginx/values.yaml",
                "content": "replicas: 1"
            }
        }
    },
    "requestID": "d00bd380-2427-4cec-8404-fe23488475e2"
}
```
