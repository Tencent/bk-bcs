### Description

List template file folders

### Method and Path

`GET /clusterresources/v1/projects/{project_code}/template/spaces`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| project_code | path | string | Yes | Project code |
| name | query | string | No | Template folder name |
| tags | query | string[] | No | Template folder tags, can be specified multiple times |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{project_code}/template/spaces' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

```json
{
  "code": 0,
  "message": "OK",
  "requestID": "9dde39deb338492fae6a919ef9423223",
  "data": [
    {
      "description": "",
      "fav": true,
      "id": "66601e6e608f57b998ce2b15",
      "name": "test_multi",
      "projectCode": "testprojectli",
      "tags": []
    },
    {
      "description": "这是一款开源的吃豆游戏的配置模板集",
      "fav": true,
      "id": "66601e71608f57b998ce2b21",
      "name": "示例模板集",
      "projectCode": "testprojectli",
      "tags": []
    },
    {
      "description": "",
      "fav": false,
      "id": "66d6abc5a20aaf825a74b9d4",
      "name": "/_我是克隆来的",
      "projectCode": "testprojectli",
      "tags": []
    },
    {
      "description": "",
      "fav": false,
      "id": "668cfe58e321922fe90388c1",
      "name": "AIDev-Demo",
      "projectCode": "testprojectli",
      "tags": []
    },
    {
      "description": "",
      "fav": false,
      "id": "66c730695f26f75b94c7c39a",
      "name": "AIDev-Demo_1724330089",
      "projectCode": "testprojectli",
      "tags": []
    }
  ],
  "webAnnotations": null
}
```
