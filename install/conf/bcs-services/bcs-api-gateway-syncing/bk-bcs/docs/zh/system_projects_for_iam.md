### 描述

权限中心拉取项目接口（应用态）

### 请求方法与路径

`GET /system/bcsproject/v1/projects_for_iam`

### 认证

只认证应用，不认证用户。

### 请求参数

无

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/system/bcsproject/v1/projects_for_iam' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}'
```

### 响应示例

```json
{
    "code": 0,
    "message": "success",
    "data": [
        {
            "name": "test-project",
            "projectID": "xxxx23c8xxxx499eb3990b6a59a23b9f",
            "projectCode": "project-xxx",
            "businessID": "100",
            "managers": "testuser1,testuser2",
            "bkmSpaceBizID": 123,
            "bkmSpaceName": "test-project"
        }
    ],
    "requestID": "12341234ed2e44012348bf33b054a564"
}
```
