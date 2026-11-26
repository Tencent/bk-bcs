### 描述

更新节点注解

### 请求方法与路径

`PUT /clustermanager/v1/node/annotations`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

无

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| nodes | object[] | 否 | 节点列表 |
| nodes[].nodeName | string | 否 | 节点名称 |
| nodes[].annotations | map<string, string> | 否 |  |
| clusterID | string | 否 | 更新节点所属的clusterID |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/node/annotations' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "nodes": [
    {}
  ],
  "clusterID": ""
}'
```
