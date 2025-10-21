# URL Redirection Service
A lightweight URL shortener API built in Go with Clean Architecture.
Designed to be consumed by other APIs that need to shorten links dynamically — particularly useful for temporary URLs such as AWS S3 signed links.

>[!WARNING]
> Access to this service requires a valid API key and secret. Please contact the project administrator to obtain credentials.

### Tech Stack
This API is built with:

![Docker](https://img.shields.io/badge/docker-black.svg?style=for-the-badge&logo=docker&logoColor=blue)
![Go](https://img.shields.io/badge/go-black.svg?style=for-the-badge&logo=go&logoColor=blue)

### How to use
#### Sample request to shorten a link:
```shell
curl --request POST \
  --url http://localhost:8080/link \
  --header 'Authorization: Bearer <your-bearer-token-here>' \
  --header 'Content-Type: application/json' \
  --header 'User-Agent: insomnia/10.3.1' \
  --data '{
	"url": "https://my-bucket.s3.amazonaws.com/sample-object.txt?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Credential=AKIAIOSFODNN7EXAMPLE%2F20250505%2Fus-east-1%2Fs3%2Faws4_request&X-Amz-Date=20250505T120000Z&X-Amz-Expires=3600&X-Amz-SignedHeaders=host&X-Amz-Signature=fakeexamplesignature1234567890abcdef1234567890abcdef1234567890abcdef1234"
}'
```

#### Redirect using the generated UUID:

```shell
curl --request GET \
  --url http://localhost:8080/<generated-uuid>
  --header 'Content-Type: application/json' \
  --header 'User-Agent: insomnia/10.3.1'
```

### Contributing
Ideas, bug reports, and suggestions for improvement are welcome!
Feel free to open an issue or submit a pull request.
