### 描述

节点可调度态

节点设置可调度状态。

### 请求方法与路径

`PUT /clustermanager/v1/node/uncordon`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

无

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| nodes | string[] | 否 | 节点名称列表，和节点内网IP列表二选一，优先节点名称列表 |
| innerIPs | string[] | 否 | 节点内网IP列表 |
| clusterID | string | 否 | 更新节点所属的clusterID |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/node/uncordon' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "nodes": [
    ""
  ],
  "innerIPs": [
    ""
  ],
  "clusterID": ""
}'
```
