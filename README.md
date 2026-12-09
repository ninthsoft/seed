# seed

`seed` 是一个基于 Go `net/http` 的轻量 Web 框架，提供路由、中间件、请求绑定、响应封装和 HTTP Server 生命周期管理。项目也提供 Go 1.27 泛型方法支持下的类型化 Endpoint，可在编译期保留业务数据类型并进行转换。

## 要求

- Go **1.27.3 或更高版本**

## 安装

```sh
go get github.com/ninthsoft/seed
```

## 快速开始

```go
package main

import (
	"context"
	"log"
	"net/http"

	"github.com/ninthsoft/seed"
	"github.com/ninthsoft/seed/middleware"
)

func main() {
	app := seed.New()
	app.Use(middleware.Logger, middleware.Recoverer)

	app.HandleFunc(http.MethodGet, "/health", func(ctx context.Context, req seed.Request) seed.Response {
		return seed.JsonResponse(http.StatusOK, map[string]string{"status": "ok"})
	})

	log.Fatal(app.Run())
}
```

默认监听 `:8080`。`HandleFunc` 接受 `seed.HandlerFunc`，其签名为：

```go
func(ctx context.Context, req seed.Request) seed.Response
```

也可以使用标准库的 `http.Handler` 注册路由：

```go
app.HandleStd(http.MethodGet, "/metrics", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}))
```

多个 HTTP 方法可用逗号分隔：

```go
app.HandleFunc("GET,POST", "/resource", handler)
```

## 路由分组和中间件

通过 `Use` 注册全局中间件。中间件按注册顺序执行；需要恢复 panic 时，通常让 Logger 位于 Recoverer 之前：

```go
app.Use(middleware.Logger, middleware.Recoverer)
```

路由组可添加前缀和仅作用于该组的中间件：

```go
app.Group("/api", func(r seed.Router) {
	r.HandleFunc(http.MethodGet, "/users", listUsers)
	r.HandleFunc(http.MethodPost, "/users", createUser)
}, authMiddleware)
```

`HandleFunc` 和 `HandleStd` 也支持路由级中间件：

```go
app.HandleFunc(http.MethodGet, "/admin", adminPage, authMiddleware)
```

框架提供的常用中间件位于 `github.com/ninthsoft/seed/middleware`：

- `Logger` / `RequestLogger`：请求日志。
- `Recoverer`：捕获 handler 中的 panic 并返回 HTTP 500。
- `Timeout(d)`：为请求 context 设置超时。下游 handler 应检查 `ctx.Done()` 并及时返回。
- `CORS`：允许任意来源的非凭据跨域请求；由于使用 `Access-Control-Allow-Origin: *`，不会启用跨域凭据。
- `RealIP`：从代理头读取客户端 IP。仅在请求来自可信代理、且代理会覆盖这些头时使用。

## 请求读取与绑定

`seed.Request` 提供 Query、PostForm、Header、Cookie、RemoteAddr 等读取方法：

```go
app.HandleFunc(http.MethodGet, "/greeting", func(ctx context.Context, req seed.Request) seed.Response {
	name := req.QueryDefault("name", "guest")
	return seed.JsonResponse(http.StatusOK, map[string]string{"message": "hello " + name})
})
```

`bind.NewBinder` 提供带类型的 JSON、Query、Form、PostForm 和 MultipartForm 绑定。未指定绑定类型时默认为 JSON：

```go
type createUserInput struct {
	Name string `json:"name" schema:"name" validate:"required"`
	Age  int    `json:"age" schema:"age"`
}

func createUser(ctx context.Context, req seed.Request) seed.Response {
	input, err := bind.NewBinder(req).Decode[createUserInput]()
	if err != nil {
		return render.JSON(ctx, nil, err)
	}
	return render.JSON(ctx, input, nil)
}
```

选择其他数据源时传入 `bind.BindType`：

```go
input, err := bind.NewBinder(req, bind.Query).Decode[createUserInput]()
```

可选值包括 `bind.JSON`、`bind.Query`、`bind.Form`、`bind.PostForm` 和 `bind.MultipartForm`。旧的 `bind.Should(req, &dst, bind.JSON)` API 仍可使用。

## 类型化 Endpoint（Go 1.27+）

`seed.Endpoint[T]` 将请求处理结果保留为具体类型。`Map[U]` 可转换结果，`FlatMap[U]` 可执行可能失败的后续步骤，最后通过 `render.JSONRenderer` 接入现有路由：

```go
type createUserInput struct {
	Name string `json:"name" validate:"required"`
}

type user struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

endpoint := seed.NewEndpoint(func(ctx context.Context, req seed.Request) (createUserInput, error) {
	return bind.NewBinder(req).Decode[createUserInput]()
}).FlatMap(func(ctx context.Context, req seed.Request, input createUserInput) (user, error) {
	// 在这里调用业务逻辑或存储层。
	return user{ID: 1, Name: input.Name}, nil
}).Map(func(u user) map[string]any {
	return map[string]any{"user": u}
})

app.HandleFunc(http.MethodPost, "/users", (render.JSONRenderer{}).Handler(endpoint))
```

当 Endpoint 返回错误时，转换步骤会停止，renderer 收到结果类型的零值和该错误。默认 JSON renderer 将响应格式化为 `code`、`msg`、`data` 字段；默认 HTTP 状态码为 200。需要按错误设置不同 HTTP 状态码时，可提供自定义 `render.JsonRender`：

```go
renderer := render.JSONRenderer{Formatter: myJSONRenderer}
app.HandleFunc(http.MethodPost, "/users", renderer.Handler(endpoint))
```

## 响应

```go
seed.JsonResponse(http.StatusCreated, map[string]string{"id": "u-123"})
seed.HtmlResponse(http.StatusOK, "<h1>Welcome</h1>")
seed.NopResponse(http.StatusNoContent)
```

`Response.WriteTo` 写入状态码和响应内容。JSON 响应使用 `application/json; charset=utf-8`，HTML 响应使用 `text/html; charset=utf-8`。状态码传 `0` 时默认为 HTTP 200。

## 静态文件

```go
app.Static("/static/*filepath", http.Dir("./public"))
```

静态文件路由必须以 `/*filepath` 结尾。

## HTTP Server 配置与关闭

可以替换默认 Server 配置，再调用 `Run`：

```go
app.SetHTTPServer(&http.Server{
	Addr:              ":9090",
	ReadHeaderTimeout: 5 * time.Second,
})

if err := app.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
	log.Fatal(err)
}
```

服务运行在单独的 goroutine 时，可使用带 deadline 的 context 优雅关闭：

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

if err := app.Shutdown(ctx); err != nil {
	log.Printf("shutdown: %v", err)
}
```

HTTPS 可调用 `app.RunTLS(certFile, keyFile)`。

## 测试

```sh
go test ./...
go test -race ./...
```
