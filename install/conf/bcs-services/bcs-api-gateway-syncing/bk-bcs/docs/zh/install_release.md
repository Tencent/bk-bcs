### 描述

安装 release

### 请求方法与路径

`POST /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterID | path | string | 是 | 集群 ID |
| namespace | path | string | 是 | 命名空间名称 |
| name | path | string | 是 | 目标名称（仓库、Chart、Release 或集群组件，取决于接口路径） |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| repository | string | 否 | Chart 所属仓库 |
| chart | string | 否 | Chart 名称 |
| version | string | 否 | Chart 版本 |
| values | string[] | 否 | values 文件内容，越靠后优先级越高 |
| args | string[] | 否 | 额外 Helm 参数 |
| valueFile | string | 否 | 上一次更新使用的 values 文件 |
| operator | string | 否 | 操作者 |
| env | string | 否 | 环境 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "repository": "",
  "chart": "",
  "version": "",
  "values": [
    ""
  ],
  "args": [
    ""
  ],
  "valueFile": "",
  "operator": "",
  "env": ""
}'
```

### 响应示例

```json
{
    "code": 0,
    "message": "success",
    "result": true,
    "requestID": "a2a46e9a-9c4d-4547-8b40-82373ce0b9ff"
}
```
