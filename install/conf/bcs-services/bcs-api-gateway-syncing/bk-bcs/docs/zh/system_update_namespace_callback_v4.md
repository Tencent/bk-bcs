### 描述

更新共享集群命名空间 ITSM 回调（应用态）

### 请求方法与路径

`POST /system/bcsproject/v1/projects/sharedclusters/namespaces/callback/update`

### 认证

只认证应用，不认证用户。

### 请求参数

无

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| title | string | 否 | ITSM 单据标题 |
| id | string | 否 | ITSM 单号 ID |
| status | string | 否 | ITSM 单据状态 |
| approveResult | boolean | 否 | 单据审批结果 |
| ticketUrl | string | 否 | ITSM 单据链接 |
| formData | object | 否 | ITSM 单据数据 |
| formData.title | string | 否 | ITSM 单据标题 |
| formData.projectCode | string | 否 | 项目英文名 |
| formData.clusterId | string | 否 | 集群 ID |
| formData.namespace | string | 否 | 命名空间 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/system/bcsproject/v1/projects/sharedclusters/namespaces/callback/update' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "title": "",
  "id": "",
  "status": "",
  "approveResult": false,
  "ticketUrl": "",
  "formData": {}
}'
```

### 响应示例

```json
{
    "code": 0,
    "message": "success",
    "data": "",
    "requestID": "894f7249f43c4e5xxxx9207058045e8e",
    "result": true
}
```
