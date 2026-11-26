### 描述

更新命名空间的所有变量值

### 请求方法与路径

`PUT /bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/variables`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterID | path | string | 是 | 集群 ID |
| namespace | path | string | 是 | 命名空间名称 |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| data | object[] | 否 | 命名空间变量值 |
| data[].id | string | 否 | 变量ID |
| data[].key | string | 否 | 变量key |
| data[].name | string | 否 | 变量名称 |
| data[].scope | string | 否 | 变量作用域 |
| data[].value | string | 否 | 变量的值 |
| data[].clusterID | string | 否 | 集群ID |
| data[].namespace | string | 否 | 命名空间 |
| data[].clusterName | string | 否 | 集群名称 |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/variables' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "data": [
    {}
  ]
}'
```
