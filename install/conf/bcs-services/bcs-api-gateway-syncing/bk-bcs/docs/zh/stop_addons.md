### 描述

停止集群组件运行

停止组件实例运行，保留配置相关信息。

### 请求方法与路径

`PUT /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/addons/{name}/stop`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterID | path | string | 是 | 集群 ID |
| name | path | string | 是 | 目标名称（仓库、Chart、Release 或集群组件，取决于接口路径） |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/addons/{name}/stop' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
