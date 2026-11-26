### 描述

获取集群命名空间列表

### 请求方法与路径

`GET /bcsproject/v1/projects/{projectIDOrCode}/clusters/{clusterID}/native/namespaces`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectIDOrCode | path | string | 是 | 项目 ID 或英文名 |
| clusterID | path | string | 是 | 集群 ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectIDOrCode}/clusters/{clusterID}/native/namespaces' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### 响应示例

```json
{
    "code": 0,
    "message": "success",
    "data": [
        {
            "uid": "c4eb240e-1234-1234-1234-6c41580839dc",
            "name": "ieg-testproject-test",
            "status": "Active",
            "createTime": "2022-09-01 02:58:19",
            "projectID": "xxxxxc8b5de5440a887a1c5126cxxxxx",
            "projectCode": "testproject"
        }
    ],
    "requestID": "9f5eb04c2cb1436cae9af75c4a43bd6f",
    "web_annotations": null
}
```
