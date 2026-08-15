# 练习 #14：Panic/Recover 中间件

[![练习状态：已发布](https://img.shields.io/badge/exercise%20status-released-green.svg?style=for-the-badge)](https://gophercises.com/exercises/recover)

## 练习详情

在 recover 练习中，我们将研究 Go 中的 `panic` 和 `recover` 机制，并利用它们为 HTTP 服务器创建中间件。

给定一个可能发生 panic 的简单 Web 服务器（参见 `main.go`），创建一个 `http.Handler` 来包装现有的 mux，使其能够从任何 panic 中恢复，并完成以下操作：

1. 记录错误以及堆栈跟踪。
2. 当 panic 发生时，将状态码设置为 `http.StatusInternalServerError`（500）。
3. 当 panic 发生时，写入一条"Something went wrong"（出错了）消息。
4. 确保即使 handler 在 panic 发生之前已经开始向 `http.ResponseWriter` 写入内容，也不会设置部分写入的内容和 200 响应头（这一点可能比较棘手）。
5. 如果环境设置为开发环境，则将堆栈跟踪和错误同时打印到网页和日志中。否则，默认使用第（3）条中描述的"Something went wrong"消息。

## 附加练习

作为附加练习，你还可以研究如何确保不丢失功能，例如实现 [http.Flusher](https://golang.org/pkg/net/http/#Flusher) 或 [http.Hijacker](https://golang.org/pkg/net/http/#Hijacker) 接口。

## 有用的链接

- <https://blog.golang.org/defer-panic-and-recover>
