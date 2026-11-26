### 描述

查询series（应用态）

### 请求方法与路径

`POST /system/v4/monitor/query/api/v1/series`

### 认证

只认证应用，不认证用户。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| X-Tenant-Project-Code | header | string | 是 | 查询所属的项目英文名 |
| X-Operator | header | string | 否 | 操作人，仍需通过后端身份认证与项目权限校验 |
| match[] | query | string[] | 是 | 时间序列选择器，至少一个，标签需包含 cluster_id |
| start | query | string | 否 | 开始时间，RFC3339 或 Unix 秒级时间戳 |
| end | query | string | 否 | 结束时间，RFC3339 或 Unix 秒级时间戳 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/system/v4/monitor/query/api/v1/series?match[]={match[]}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}' \
  -H 'X-Tenant-Project-Code: {X-Tenant-Project-Code}'
```
