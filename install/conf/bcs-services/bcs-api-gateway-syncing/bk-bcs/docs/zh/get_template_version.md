### 描述

获取模板文件版本详情

### 请求方法与路径

`POST /clusterresources/v1/projects/{project_code}/template/detail`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| project_code | path | string | 是 | 项目英文名 |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| templateSpace | string | 是 | 模板文件夹名称 |
| templateName | string | 是 | 模板文件名称 |
| version | string | 是 | 模板文件版本 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{project_code}/template/detail' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "templateSpace": "",
  "templateName": "",
  "version": ""
}'
```

### 响应示例

```json
{
  "code": 0,
  "message": "OK",
  "requestID": "202d9cf7-20d2-4ba5-81c8-7d035ae9bd65",
  "data": {
    "content": "xxx",
    "createAt": 1718873051,
    "creator": "xxx",
    "description": "1",
    "draft": false,
    "editFormat": "yaml",
    "id": "6673ebdb1ccfc76b10630c86",
    "latest": false,
    "projectCode": "testprojectli",
    "templateName": "template-1718613671",
    "templateSpace": "boweiguan",
    "version": "7.0.0"
  },
  "webAnnotations": null
}
```
