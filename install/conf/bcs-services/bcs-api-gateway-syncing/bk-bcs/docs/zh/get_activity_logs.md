### 描述

获取 bcs 操作记录

### 请求方法与路径

`GET /v4/usermanager/v3/projects/{project_code}/activity_logs`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| project_code | path | string | 是 | 项目英文名 |
| resource_type | query | string | 否 | 资源类型过滤 |
| activity_type | query | string | 否 | 操作类型过滤 |
| status | query | string | 否 | 操作状态过滤 |
| start_time | query | integer | 否 | 开始时间，Unix 秒级时间戳 |
| end_time | query | integer | 否 | 结束时间，Unix 秒级时间戳 |
| limit | query | integer | 否 | 返回记录数量上限，默认 10 |
| offset | query | integer | 否 | 分页偏移量 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/v4/usermanager/v3/projects/{project_code}/activity_logs' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### 响应示例

```json
{
    "code": 0,
    "message": "success",
    "data": {
        "count": 1,
        "results": [
            {
                "id": "1",
                "username": "admin",
                "project_code": "testproject",
                "resourceType": "cluster",
                "resourceName": "test-cluster",
                "activity_type": "update",
                "action": "create",
                "source_ip": "1.1.1.1",
                "status": "success",
                "created_at": "2024-01-01T00:00:00Z"
            }
        ]
    },
    "requestID": "894f7249f43c4e5xxxx9207058045e8e"
}
```
