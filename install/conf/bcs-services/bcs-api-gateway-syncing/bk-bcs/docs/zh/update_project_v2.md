### 描述

更新项目

更新项目信息（v2）。适用于需要执行写操作或修改项目资源的场景。需提供项目 ID 与请求体。返回结果可用于判断操作是否成功。

### 请求方法与路径

`PUT /bcsproject/v2/projects/{projectID}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectID | path | string | 是 | 项目 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| kind | string | 否 | 项目中集群类型, 可选k8s/mesos, 未来该字段可能废弃 |
| name | string | 否 | 项目中文名称, 长度不能超过64字符 |
| labels | map<string, string> | 否 |  |
| managers | string | 否 | 项目管理员 |
| useBKRes | boolean | 否 | 是否使用蓝鲸提供的资源池, 主要用于资源计费, 默认false |
| isOffline | boolean | 否 | 项目是否已经下线, 默认false |
| quotaAttr | object | 否 | 项目属性 |
| quotaAttr.endTime | string | 否 | 截止供应时间 UTC格式 |
| quotaAttr.startTime | string | 否 | 开始供应时间 UTC格式 |
| quotaAttr.computeType | string | 否 | 计算类型 |
| quotaAttr.sourceBkBizIDs | string | 否 | 资源来源业务ID列表 |
| quotaAttr.SourceBkBizNames | string | 否 | 资源来源业务名称 |
| quotaAttr.purchaseDurationType | string | 否 | 购买时长类型 |
| quotaAttr.purchaseDurationSettings | string | 否 | 购买时长配置 |
| businessID | string | 否 | 项目绑定的蓝鲸CMDB中业务ID信息 |
| annotations | map<string, string> | 否 |  |
| description | string | 否 | 项目简要描述 |
| projectCode | string | 否 | 项目编码(英文缩写), 全局唯一, 长度不能超过64字符 |
| quotaSharedEnabled | boolean | 否 | 是否启用额度共享 |
| quotaSharedProjectList | object[] | 否 | 额度共享配置 |
| quotaSharedProjectList[].projectID | string | 否 | 项目ID |
| quotaSharedProjectList[].usageLimit | object | 否 | 项目配额信息 |
| quotaSharedProjectList[].usageLimit.quotaNum | string | 否 | 配额数量（整机数量） |
| quotaSharedProjectList[].usedAmount | object | 否 | 项目配额信息 |
| quotaSharedProjectList[].usedAmount.quotaNum | string | 否 | 配额数量（整机数量） |
| quotaSharedProjectList[].projectCode | string | 否 | 项目Code |
| quotaSharedProjectList[].projectName | string | 否 | 项目名称 |
| quotaSharedProjectList[].shareStrategy | string | 否 | 共享策略 |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v2/projects/{projectID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "kind": "",
  "name": "",
  "labels": {},
  "managers": "",
  "useBKRes": false,
  "isOffline": false,
  "quotaAttr": {},
  "businessID": "",
  "annotations": {},
  "description": "",
  "projectCode": "",
  "quotaSharedEnabled": false,
  "quotaSharedProjectList": [
    {}
  ]
}'
```
