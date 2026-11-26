### 描述

检测项目活跃度（应用态）

### 请求方法与路径

`GET /system/bcsproject/v1/projects/{project_code}/active`

### 认证

只认证应用，不认证用户。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| project_code | path | string | 是 | 项目英文名 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/system/bcsproject/v1/projects/{project_code}/active' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}'
```

### 响应示例

```json
{
    "code": 0,
    "message": "success",
    "data": {
        "isActive": true
    },
    "requestID": "894f7249f43c4e5xxxx9207058045e8e"
}
```
