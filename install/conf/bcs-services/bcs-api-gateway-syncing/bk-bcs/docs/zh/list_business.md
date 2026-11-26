### 描述

获取业务列表

### 请求方法与路径

`GET /bcsproject/v1/business`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| useBCS | query | boolean | 否 | 业务是否开启 BCS 容器服务 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/business' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### 响应示例

```json
{
    "code": 0,
    "message": "success",
    "data": [
        {
            "businessID": "100000",
            "name": "test-biz",
            "maintainer": ["testuser"]
        }
    ],
    "requestID": "894f7249f43c4e5xxxx9207058045e8e",
    "web_annotations": {
        "perms": null
    }
}
```
