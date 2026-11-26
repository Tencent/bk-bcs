### 描述

创建项目

创建项目信息。

### 请求方法与路径

`POST /bcsproject/v1/projects`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

无

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| BGID | string | 否 | 事业群ID, 保留字段, 默认为0 |
| kind | string | 否 | 项目中集群类型, 可选k8s/mesos |
| name | string | 是 | 项目中文名称, 长度不能超过64字符 |
| BGName | string | 否 | 事业群名称, 保留字段, 默认为空 |
| deptID | string | 否 | 部门ID, 保留字段, 默认为0 |
| labels | map<string, string> | 否 |  |
| creator | string | 否 | 项目创建者 |
| centerID | string | 否 | 中心ID, 保留字段, 默认为0 |
| deptName | string | 否 | 部门名称, 保留字段, 默认为空 |
| isSecret | boolean | 否 | 是否为保密项目, 默认为false |
| useBKRes | boolean | 否 | 是否使用蓝鲸提供的资源池, 主要用于资源计费, 默认false |
| isOffline | boolean | 否 | 项目是否已经下线, 默认false |
| projectID | string | 否 | 项目ID, 全局唯一, 长度为32位字符串, 自动生成 |
| businessID | string | 否 | 项目绑定的蓝鲸CMDB中业务ID信息 |
| centerName | string | 否 | 中心名称, 保留字段, 默认为空 |
| createTime | string | 否 | 创建时间 |
| deployType | integer | 否 | 业务部署类型, 保留字段, 1:物理机部署, 2:容器部署 |
| annotations | map<string, string> | 否 |  |
| description | string | 否 | 项目描述, 尽量限制在100字符 |
| projectCode | string | 是 | 项目编码(英文缩写), 全局唯一, 长度不能超过64字符 |
| projectType | integer | 否 | 项目类型, 保留字段, 默认为0, 可选 1:手游, 2:端游, 3:页游, 4:平台产品, 5:支撑产品 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "name": "",
  "projectCode": ""
}'
```
