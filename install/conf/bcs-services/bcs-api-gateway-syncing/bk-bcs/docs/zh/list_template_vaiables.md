### 描述

获取模板文件变量

### 请求方法与路径

`POST /clusterresources/v1/projects/{project_code}/template/variables`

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
| clusterID | string | 是 | 集群 ID |
| namespace | string | 是 | 命名空间 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{project_code}/template/variables' \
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
  "requestID": "9847f3f0-4b23-426a-bdbd-388672b0e17c",
  "data": {
    "vars": [
      {
        "key": "replicas",
        "readonly": false,
        "value": ""
      }
    ]
  },
  "webAnnotations": null
}
```
