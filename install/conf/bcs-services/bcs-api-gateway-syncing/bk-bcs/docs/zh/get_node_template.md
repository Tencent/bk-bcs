### 描述

查询项目下的具体节点模版详情

### 请求方法与路径

`GET /clustermanager/v1/projects/{projectID}/nodetemplates/{nodeTemplateID}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectID | path | string | 是 | 项目 ID |
| nodeTemplateID | path | string | 是 | 节点模板 ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/projects/{projectID}/nodetemplates/{nodeTemplateID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
