# 练习 #2：URL 短链接服务

[![exercise status: released](https://img.shields.io/badge/exercise%20status-released-green.svg?style=for-the-badge)](https://gophercises.com/exercises/urlshort)

## 练习详情

本练习的目标是创建一个 [http.Handler](https://golang.org/pkg/net/http/#Handler)，它能够检查每个传入 Web 请求的路径，并判断是否应该将用户重定向到新页面，就像 URL 短链接服务那样。

例如，如果我们设置了一条从 `/dogs` 到 `https://www.somesite.com/a-story-about-dogs` 的重定向规则，那么当收到路径为 `/dogs` 的传入请求时，我们就会将其重定向到目标地址。

要完成此练习，你需要实现 [handler.go](https://github.com/gophercises/urlshort/blob/master/handler.go) 中已打桩的方法。文件中包含了大量注释，解释了每个方法应该做什么。同时还有一个 [main/main.go](https://github.com/gophercises/urlshort/blob/master/main/main.go) 源文件，该文件使用了本包来帮助你测试代码，并让你了解程序应该做什么。

建议先将 main.go 中所有与 `YAMLHandler` 函数相关的代码注释掉，优先实现 `MapHandler` 函数。

在 `MapHandler` 可以正常工作后，再专注于使用 [gopkg.in/yaml.v2](https://godoc.org/gopkg.in/yaml.v2) 包解析 YAML。*注意：如果你还没有安装这个包，需要先执行 `go get` 来获取它。*

完成 YAML 解析后，尝试将数据转换为 map，然后利用 `MapHandler` 来完成 `YAMLHandler` 的实现。例如，你最终可能会写出类似下面这样的代码：

```go
func YAMLHandler(yaml []byte, fallback http.Handler) (http.HandlerFunc, error) {
  parsedYaml, err := parseYAML(yaml)
  if err != nil {
    return nil, err
  }
  pathMap := buildMap(parsedYaml)
  return MapHandler(pathMap, fallback), nil
}
```

但要使上述代码正常工作，你需要自己创建 `parseYAML` 和 `buildMap` 这样的函数。这将让你获得处理 YAML 数据的丰富经验。

## 附加挑战

作为额外的练习，你还可以…

1. 更新 [main/main.go](https://github.com/gophercises/urlshort/blob/master/main/main.go) 源文件，使其接受 YAML 文件作为命令行参数，然后从文件中加载 YAML，而不是从字符串中加载。
2. 构建一个 `JSONHandler`，实现相同的功能，但从 JSON 数据中读取。
3. 构建一个不从 map 读取、而是从数据库中读取的 Handler。使用 BoltDB、SQL 还是其他数据库完全由你决定。
(学生注：写不动数据库部分，有时间再研究:D)
