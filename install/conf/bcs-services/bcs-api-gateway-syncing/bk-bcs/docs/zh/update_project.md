### 描述

更新项目

更新项目信息。

### 请求方法与路径

`PUT /bcsproject/v1/projects/{projectID}`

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
| creator | string | 否 | 创建人 |
| updater | string | 否 | 更新者 |
| managers | string | 否 | 项目管理员 |
| useBKRes | boolean | 否 | 是否使用蓝鲸提供的资源池, 主要用于资源计费, 默认false |
| isOffline | boolean | 否 | 项目是否已经下线, 默认false |
| businessID | string | 否 | 项目绑定的蓝鲸CMDB中业务ID信息 |
| annotations | map<string, string> | 否 |  |
| description | string | 否 | 项目简要描述 |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "kind": "",
  "name": "",
  "labels": {},
  "creator": "",
  "updater": "",
  "managers": "",
  "useBKRes": false,
  "isOffline": false,
  "businessID": "",
  "annotations": {},
  "description": ""
}'
```
