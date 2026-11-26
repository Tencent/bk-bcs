### 描述

查询模板文件详情

### 请求方法与路径

`GET /clusterresources/v1/projects/{project_code}/template_metadatas/{id}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| project_code | path | string | 是 | 项目英文名 |
| id | path | string | 是 | 模板文件元数据 ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{project_code}/template_metadatas/{id}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### 响应示例

```json
{
  "code": 0,
  "message": "OK",
  "requestID": "34f78db7-cf02-4b47-a28d-0b199d252c86",
  "data": {
    "createAt": 1717500971,
    "creator": "xxx",
    "description": "",
    "draftContent": "",
    "draftEditFormat": "",
    "draftVersion": "",
    "id": "xxxx",
    "isDraft": false,
    "name": "deployment-1.yaml",
    "projectCode": "testprojectli",
    "resourceType": [
      "Deployment"
    ],
    "tags": [],
    "templateSpace": "test_multi",
    "templateSpaceID": "xxxx",
    "updateAt": 1717501308,
    "updator": "xxx",
    "version": "v1",
    "versionID": "xxx",
    "versionMode": 0
  },
  "webAnnotations": null
}
```
