### Description

Deploy template files

### Method and Path

`POST /clusterresources/v1/projects/{project_code}/template/deploy`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| project_code | path | string | Yes | Project code |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| templateVersions | string[] | No | List of template file version IDs |
| variables | map<string, string> | No | Template file variable values |
| clusterID | string | Yes | Target cluster ID |
| namespace | string | Yes | Target namespace |
| values | string | No | Values content of the template set |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{project_code}/template/deploy' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "clusterID": "",
  "namespace": ""
}'
```

### Response Example

```json
{
  "code": 0,
  "message": "OK",
  "requestID": "39012af3-4b12-476c-baa2-669883ad297e",
  "data": null,
  "webAnnotations": null
}
```
