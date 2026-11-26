### 描述

查询用户有权限的项目

### 请求方法与路径

`GET /bcsproject/v1/authorized_projects`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| all | query | boolean | 否 | 查询全量项目；查询有权限的项目时，返回所有项目及权限信息 |
| kind | query | string | 否 | 按项目集群类型过滤，如 k8s、mesos |
| searchKey | query | string | 否 | 仅 all=true 时生效，按项目名称或英文名模糊查询，或按项目 ID、业务 ID 精确查询 |
| offset | query | string | 否 | 分页偏移量；查询有权限的项目时仅 all=true 生效 |
| limit | query | string | 否 | 每页数量；查询有权限的项目时仅 all=true 生效 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/authorized_projects' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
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
        "requestID": "894f7249f43c4e5xxxx9207058045e8e"
    }
}
```
