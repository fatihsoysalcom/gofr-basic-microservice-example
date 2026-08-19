# GoFr Basic Microservice Example

This example demonstrates a foundational microservice built using the Go programming language and the GoFr framework. It sets up a simple web server with two endpoints: `/hello` which returns a personalized greeting, and `/health` for basic status checks. This showcases the core principles of defining routes and handling HTTP requests within a GoFr application.

## Language

`go`

## How to Run

1. Ensure Go (v1.18+) is installed on your system.
2. In the directory containing `main.go`, run `go mod init example.com/gofr-microservice` (you can use any module name) and then `go mod tidy` to download the GoFr dependency.
3. Execute `go run main.go` to start the server. Access `http://localhost:8000/hello` or `http://localhost:8000/hello?name=GoFrUser` in your browser or with `curl`.

## Original Article

This example accompanies the Turkish article: [Go ile Mikroservisler Oluşturmaya Pratik Bir Giriş: GoFr ile Tanışın](https://fatihsoysal.com/blog/go-ile-mikroservisler-olusturmaya-pratik-bir-giris-gofr-ile-tanisin/).

## License

MIT — see [LICENSE](LICENSE).
