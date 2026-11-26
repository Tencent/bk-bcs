### Description

Filter the node templates of the specified project by query conditions; all node templates of the project are returned when the conditions are empty. Suitable for finding reusable node initialization configurations or locating a template by node template ID. The projectID path parameter is required; nodeTemplateID is optional for exact filtering. Returns the list of node templates, including template name, OS, labels, taints, scripts, runtime, and image configuration.

### Method and Path

`GET /clustermanager/v1/projects/{projectID}/nodetemplates`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectID | path | string | Yes | Project ID |
| nodeTemplateID | query | string | No | Node template ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/projects/{projectID}/nodetemplates' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
