### 描述

获取 chart version 详情

### 请求方法与路径

`GET /helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}/versions/{version}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| repoName | path | string | 是 | Helm 仓库名称 |
| name | path | string | 是 | 目标名称（仓库、Chart、Release 或集群组件，取决于接口路径） |
| version | path | string | 是 | Chart 版本 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}/versions/{version}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### 响应示例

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
