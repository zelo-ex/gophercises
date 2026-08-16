# 练习 #15：使用 Chroma 开发 Panic/Recover 中间件

[![exercise status: released](https://img.shields.io/badge/exercise%20status-released-green.svg?style=for-the-badge)](https://gophercises.com/exercises/recover_chroma)


## 练习详情

在 [recover](https://gophercises.com/exercises/recover) 练习中，我们学习了如何创建一些 HTTP 中间件，用来从应用中的任何 panic 中恢复，并且当处于本地开发环境时渲染堆栈跟踪信息。在本次练习中，我们将进一步改进这段代码：增加导航到 panic 堆栈跟踪中任意源文件的能力，从而在开发环境中出现问题时能更轻松地进行调试。

基于 `main.go` 中已有的 Web 服务器和恢复中间件，向应用添加以下功能：

#### 1. 一个用于在浏览器中渲染源文件的 HTTP 处理器

这里有意保持描述模糊，但我们的主要目标是更新应用，使我们能够在浏览器中查看 Go 文件的源代码。

如果你需要帮助来入门，我建议首先独立于现有应用来编写这个处理器。之后，再尝试将它添加到 `devMw` 函数中，让它仅在路径使用了特定前缀（如 `/debug/`）时才渲染页面。

#### 2. 为源文件渲染添加语法高亮

一旦源文件能在浏览器中显示，尝试使用 [chroma](https://github.com/alecthomas/chroma) 包为你的源代码添加语法高亮。

#### 3. 解析堆栈跟踪并创建链接

有了源代码处理器之后，你现在应该可以开始解析堆栈跟踪，以确定其中提到了哪些源文件。

目前只需要尝试解析出任意源文件的路径，以及堆栈跟踪所指向的文件中的行号。在我的代码中，我使用制表符和冒号（`:`）之类的字符来匹配字符串，但你可以选择任何你认为最合适的方式。

利用你的解析代码，在 `devMw` 处理器的堆栈跟踪中输出链接，使其指向可以查看源文件的正确路径。在这一步中，你可能需要使用类似 [url.Values](https://golang.org/pkg/net/url/#Values) 的东西来对源文件路径进行编码。

#### 4. 添加行高亮

Chroma 支持[行高亮](https://github.com/alecthomas/chroma#the-html-formatter)，而我们的堆栈跟踪中包含 panic 发生的行号。更新你的源代码渲染处理器以接受一个 `line` 查询参数，并将其添加到你在第 4 步创建的链接中。

## 有用的链接

- <https://gophercises.com/exercises/recover>
- <https://github.com/alecthomas/chroma>
- <https://regex-golang.appspot.com>
- <https://golang.org/pkg/regexp/>
