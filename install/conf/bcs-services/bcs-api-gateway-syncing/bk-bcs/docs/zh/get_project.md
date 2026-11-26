### 描述

获取项目详情

### 请求方法与路径

`GET /bcsproject/v1/projects/{projectIDOrCode}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectIDOrCode | path | string | 是 | 项目 ID 或英文名 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectIDOrCode}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### 响应示例

```json
{
    "code": 0,
    "message": "success",
    "data": {
        "createTime": "2006-01-02T15:04:05Z",
        "updateTime": "2006-01-02T15:04:05Z",
        "creator": "testuser",
        "updater": "testuser",
        "managers": "testuser",
        "projectID": "1xxx3xxx5xxx4xxx8xxx1xxx2xxxexxx",
        "name": "testproject",
        "projectCode": "testproject",
        "useBKRes": false,
        "description": "test",
        "isOffline": false,
        "kind": "k8s",
        "businessID": "100000",
        "businessName": "xxxxx"
    },
    "requestID": "894f7249f43c4e5xxxx9207058045e8e",
    "webAnnotations": {
        "perms": null
    }
}
```
