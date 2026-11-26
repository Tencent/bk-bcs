### 描述

更新minSize/maxSize信息

更新NodeGroup中autoscaling信息的最大最小限额，主要是协调多nodeGroup资源。

### 请求方法与路径

`POST /clustermanager/v1/nodegroup/{nodeGroupID}/boundsize`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | 是 | 节点池 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| maxSize | integer | 否 | 修改nodeGroup的autoscaling扩容上限 |
| minSize | integer | 否 | 修改nodeGroup的autoscaling扩容下限 |
| operator | string | 否 | 操作人员 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/nodegroup/{nodeGroupID}/boundsize' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "maxSize": 0,
  "minSize": 0,
  "operator": ""
}'
```
