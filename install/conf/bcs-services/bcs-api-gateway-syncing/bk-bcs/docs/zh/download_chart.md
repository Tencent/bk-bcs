### 描述

下载chart

### 请求方法与路径

`GET /helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}/versions/{version}/download`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| repoName | path | string | 是 | 仓库名称 |
| name | path | string | 是 | 资源名称 |
| version | path | string | 是 | 版本 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}/versions/{version}/download' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
