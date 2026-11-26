### Description

Get the business associated with a project

Query the CMDB business associated with the specified project, including business ID, business name, and the list of maintainers. Suitable for finding out which CMDB business a project belongs to or contacting the maintainers. The project code (projectCode) is required; it is a code that is not a 32-character string and differs from projectID. Returns the business ID (businessID), business name, and list of maintainers.

### Method and Path

`GET /bcsproject/v1/projects/{projectCode}/business`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/business' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
