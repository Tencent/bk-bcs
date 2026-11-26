### 描述

查询所有项目（应用态）

### 请求方法与路径

`GET /system/bcsproject/v1/projects`

### 认证

只认证应用，不认证用户。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectIDs | query | string | 否 | 项目 ID，多个以半角逗号分隔 |
| names | query | string | 否 | 项目中文名称，多个以半角逗号分隔 |
| projectCode | query | string | 否 | 按项目英文名过滤 |
| searchName | query | string | 否 | 按项目中文名称模糊查询 |
| kind | query | string | 否 | 按项目集群类型过滤，如 k8s、mesos |
| offset | query | string | 否 | 分页偏移量；查询有权限的项目时仅 all=true 生效 |
| limit | query | string | 否 | 每页数量；查询有权限的项目时仅 all=true 生效 |
| all | query | boolean | 否 | 查询全量项目；查询有权限的项目时，返回所有项目及权限信息 |
| businessID | query | string | 否 | 业务 ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/system/bcsproject/v1/projects' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}'
```

### 响应示例

```json
{
    "code": 0,
    "message": "success",
    "data": {
        "total": 1,
        "results": [
            {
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
            }
        ],
        "requestID": "894f7249f43c4e5xxxx9207058045e8e",
        "webAnnotations": {
            "perms": {
                "1xxx3xxx5xxx4xxx8xxx1xxx2xxxexxx": {
                    "project_create": true,
                    "project_delete": false,
                    "project_edit": false,
                    "project_view": true
                }
            }
        }
    }
}
```
