### 描述

模板文件部署

### 请求方法与路径

`POST /clusterresources/v1/projects/{project_code}/template/deploy`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| project_code | path | string | 是 | 项目英文名 |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| templateVersions | string[] | 否 | 模板文件版本 ID 列表 |
| variables | map<string, string> | 否 | 模板文件变量值 |
| clusterID | string | 是 | 目标集群 ID |
| namespace | string | 是 | 目标命名空间 |
| values | string | 否 | 模板集 values 内容 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{project_code}/template/deploy' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "clusterID": "",
  "namespace": ""
}'
```

### 响应示例

```json
{
  "code": 0,
  "message": "OK",
  "requestID": "39012af3-4b12-476c-baa2-669883ad297e",
  "data": null,
  "webAnnotations": null
}
```
