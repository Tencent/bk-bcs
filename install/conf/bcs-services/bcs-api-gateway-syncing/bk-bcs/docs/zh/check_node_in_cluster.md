### 描述

获取node信息是否存在bcs集群

检查节点是否存在bcs集群,防止误回收节点。

### 请求方法与路径

`POST /clustermanager/v1/node/available`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

无

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| innerIPs | string[] | 是 | 节点内网IP列表 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/node/available' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "innerIPs": [
    ""
  ]
}'
```
