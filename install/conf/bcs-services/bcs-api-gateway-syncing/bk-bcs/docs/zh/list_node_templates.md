### 描述

根据查询条件过滤指定项目下的节点模板列表，条件为空时默认返回该项目下所有节点模板。 适用于查找可复用的节点初始化配置，或根据节点模板 ID 定位模板信息的场景。 需要提供 projectID 路径参数，可选填 nodeTemplateID 精确过滤。 返回节点模板列表，包含模板名称、操作系统、标签、污点、脚本、运行时和镜像配置等信息。

### 请求方法与路径

`GET /clustermanager/v1/projects/{projectID}/nodetemplates`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectID | path | string | 是 | 项目 ID |
| nodeTemplateID | query | string | 否 | 节点模板ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/projects/{projectID}/nodetemplates' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
