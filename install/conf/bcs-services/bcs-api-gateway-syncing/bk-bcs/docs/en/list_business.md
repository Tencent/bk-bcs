### Description

List businesses

### Method and Path

`GET /bcsproject/v1/business`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| useBCS | query | boolean | No | Whether the business has BCS Container Service enabled |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/business' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

```json
{
    "code": 0,
    "message": "success",
    "data": [
        {
            "businessID": "100000",
            "name": "test-biz",
            "maintainer": ["testuser"]
        }
    ],
    "requestID": "894f7249f43c4e5xxxx9207058045e8e",
    "web_annotations": {
        "perms": null
    }
}
```
