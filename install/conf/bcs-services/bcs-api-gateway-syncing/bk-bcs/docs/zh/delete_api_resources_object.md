### 描述

删除 api resources资源对象

### 请求方法与路径

`DELETE /clusterresources/v1/projects/{projectCode}/clusters/{clusterID}/res_object/{resName}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterID | path | string | 是 | 集群 ID |
| resName | path | string | 是 | 资源名称 |

### 调用示例

```sh
curl -X DELETE 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{projectCode}/clusters/{clusterID}/res_object/{resName}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
