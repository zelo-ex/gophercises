# 练习 #4：HTML 链接解析器

[![exercise status: released](https://img.shields.io/badge/exercise%20status-released-green.svg?style=for-the-badge)](https://gophercises.com/exercises/link)

## 练习详情

本练习的目标是创建一个包，用于方便地解析 HTML 文件并提取所有链接（`<a href="">...</a>` 标签）。对于每个提取出的链接，你需要返回一个数据结构，其中包含 `href` 以及链接内的文本。链接内的任何 HTML 标签都应被剥离，同时去除所有多余空白（包括换行符、连续空格等）。

链接可能嵌套在不同的 HTML 元素中，你很可能会遇到类似下面这样的 HTML 代码：

```html
<a href="/dog">
  <span>Something in a span</span>
  Text not in a span
  <b>Bold text!</b>
</a>
```

在这种情况下，我们希望得到大致如下的输出：

```go
Link{
  Href: "/dog",
  Text: "Something in a span Text not in a span Bold text!",
}
```

一旦你的程序能够正常运行，尝试为其编写一些测试，以练习 Go 语言中的 testing 包。

### 注意事项

**1. 使用 x/net/html 包**

我建议使用 [x/net/html](https://godoc.org/golang.org/x/net/html) 包来完成此任务，你需要通过 `go get` 获取它。该包由 Go 团队提供，但不在标准库中。使用它可以更轻松地解析 HTML 文件。

**2. 忽略嵌套链接**

你可以忽略嵌套在另一个链接内的任何链接。例如，对于以下 HTML：

```html
<a href="#">
  Something here <a href="/dog">nested dog link</a>
</a>
```

你的代码只返回外部链接也是可以的。

**3. 先让代码跑起来，再关注边界情况**

不必追求完美的代码。这里可能会有很多边界情况，处理起来有些棘手。先覆盖最基本的用例，然后再逐步改进。

**4. 提供了一些 HTML 示例**

我在本仓库中创建了几个简单的 HTML 文件来辅助测试。它们不会覆盖所有潜在用例，但应该能帮助你开始测试代码。

**5. 第四个示例将帮助你从链接文本中移除注释**

你的第一个版本很可能会包含链接标签内注释中的文本。我当时的版本就是这样。使用 [ex4.html](ex4.html) 来测试这种情况并修复这个 bug。

*提示：查看 [NodeType](https://godoc.org/golang.org/x/net/html#NodeType) 常量，找出那些可以忽略的类型。*

## 外部资源

在本练习的解决方案中，我最终使用了 DFS（深度优先搜索），这是一种图论算法。如果你想进一步了解这方面的内容，我在 YouTube 上进行了讨论 - <https://www.youtube.com/watch?v=zboCGDMnU3I>

我有一套完整的算法和图论系列教程，不过目前尚未完结。我每天的时间总是不够用 🙁。希望有一天 *Let's Learn Algorithms* 能像 *Gophercises* 一样成为一个独立的系列。

## 附加练习

唯一的附加练习是改进你的测试和边界情况覆盖率。
