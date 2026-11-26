### 描述

创建变量

### 请求方法与路径

`POST /bcsproject/v1/projects/{projectCode}/variables`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| key | string | 是 | 变量 key，项目内唯一，长度不能超过64字符 |
| desc | string | 否 | 变量说明与描述, 限制在100字符以内 |
| name | string | 是 | 变量名称, 长度不能超过32字符 |
| scope | string | 否 | 变量作用域，取值范围：global, cluster, namespace |
| default | string | 否 | 变量默认值 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/variables' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "name": "example-name",
  "key": ""
}'
```
