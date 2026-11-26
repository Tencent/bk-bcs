### 描述

查询多个集群的元数据信息

### 请求方法与路径

`POST /clustermanager/v1/clusters/-/meta`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

无

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clusters/-/meta' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
