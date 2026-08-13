# 练习 #12：文件重命名工具

[![exercise status: released](https://img.shields.io/badge/exercise%20status-released-green.svg?style=for-the-badge)](https://gophercises.com/exercises/renamer)

## 练习详情

在本练习中，我们将通过创建一个应用程序来探索遍历文件系统的方法，该应用程序会批量重命名嵌套目录中的用户文件。具体要重命名哪些文件由你自己决定，但如果你需要一些思路，我提供了一个示例目录。它包含如下所示的文件和目录。

```
sample/
  birthday_001.txt
  birthday_002.txt
  birthday_003.txt
  birthday_004.txt
  christmas 2016 (1 of 100).txt
  christmas 2016 (2 of 100).txt
  christmas 2016 (3 of 100).txt
  christmas 2016 (4 of 100).txt
  christmas 2016 (5 of 100).txt
  nested/
    n_008.txt
    n_009.txt
    n_010.txt
```

我们程序的目标是重命名这些文件中特定的一部分。例如，我们可能想把所有以 `_NNN.txt` 结尾的文件重命名为 `(1 of 4).txt` 这样的格式。或者我们想把所有 `XXXXXX_NNN.txt` 形式的文件重命名为 `NNN - XXXXXX.txt` 这样的格式。确切的命名模式其实并不重要，真正重要的是你能编写一个只修改你明确想修改的文件、并且能够对它们进行重命名的程序。

你可能会很想尝试编写一个适用于任何命名模式的通用工具，但我建议一开始不要这样做。相反，先把几种命名模式硬编码到你的代码中，从而理解任务的需求和其中的微妙之处。一旦你理解了它们，就可以随意尝试设计一个更通用的解决方案。

## 提示与推荐使用的库

解决这个练习时，你极有可能会用到 [path/filepath](https://golang.org/pkg/path/filepath) 包。具体来说，可以看看 `Walk` 和 `WalkFunc`。

你还需要找到一种重命名文件的方法。有几种方式可以做到这一点，比如使用 `os/exec` 包，但我可能会从研究 [os.Rename](https://golang.org/pkg/os/#Rename) 函数开始。

最后，如果你尝试做一个更通用的解决方案，你大概率会用到正则表达式，也就是 [regexp](https://golang.org/pkg/regexp/) 包。

**完全坦白：** *我大概不会去创建一个通用解决方案，因为我发现这类任务在每个用例之间需要的定制程度恰到好处，以至于修改现有源代码往往比尝试创建一个能满足所有需求的通用方案更容易，不过欢迎你去尝试一下。*

## 附加题

验证你的代码可以递归地工作，如果你想的话，可以尝试做一个更通用的程序，让它能处理几种不同的文件名模式。
