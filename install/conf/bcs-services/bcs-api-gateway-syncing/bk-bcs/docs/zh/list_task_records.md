### 描述

查询任务记录列表

### 请求方法与路径

`GET /clustermanager/v1/taskrecords`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

无

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/taskrecords' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
