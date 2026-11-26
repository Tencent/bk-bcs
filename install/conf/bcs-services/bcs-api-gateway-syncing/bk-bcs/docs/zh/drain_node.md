### 描述

节点pod迁移,将节点上的 Pod 驱逐

节点pod迁移。

### 请求方法与路径

`POST /clustermanager/v1/node/drain`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

无

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| force | boolean | 否 |  |
| nodes | string[] | 否 | 节点名称列表，和节点内网IP列表二选一，优先节点名称列表 |
| dryRun | boolean | 否 |  |
| timeout | integer | 否 |  |
| innerIPs | string[] | 否 | 节点内网IP列表，和节点名称列表二选一，优先节点名称列表 |
| operator | string | 否 |  |
| selector | string | 否 |  |
| clusterID | string | 否 | pod迁移节点所属的clusterID |
| podSelector | string | 否 |  |
| deleteLocalData | boolean | 否 |  |
| disableEviction | boolean | 否 |  |
| gracePeriodSeconds | integer | 否 |  |
| ignoreAllDaemonSets | boolean | 否 |  |
| skipWaitForDeleteTimeoutSeconds | integer | 否 |  |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/node/drain' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "force": false,
  "nodes": [
    ""
  ],
  "dryRun": false,
  "timeout": 0,
  "innerIPs": [
    ""
  ],
  "operator": "",
  "selector": "",
  "clusterID": "",
  "podSelector": "",
  "deleteLocalData": false,
  "disableEviction": false,
  "gracePeriodSeconds": 0,
  "ignoreAllDaemonSets": false,
  "skipWaitForDeleteTimeoutSeconds": 0
}'
```
