# 练习 #7：CLI 任务管理器

[![练习状态：已发布](https://img.shields.io/badge/exercise%20status-released-green.svg?style=for-the-badge)](https://gophercises.com/exercises/task) <!--[![演示](https://img.shields.io/badge/demo-%E2%86%92-yellow.svg?style=for-the-badge)](https://gophercises.com/demos/cyoa/)-->

## 练习详情

在本练习中，我们将构建一个 CLI 工具，用于在终端中管理你的 TODO 事项。该工具的基本用法大致如下：

```
$ task
task 是一个用于管理 TODO 事项的 CLI 工具。

用法:
  task [command]

可用命令:
  add         向你的 TODO 列表中添加新任务
  do          将 TODO 列表中的某个任务标记为已完成
  list        列出所有未完成的任务

使用 "task [command] --help" 获取有关某个命令的更多信息。

$ task add review talk proposal
已将 "review talk proposal" 添加到你的任务列表中。

$ task add clean dishes
已将 "clean dishes" 添加到你的任务列表中。

$ task list
你有以下任务：
1. review talk proposal
2. some task description

$ task do 1
你已完成 "review talk proposal" 任务。

$ task list
你有以下任务：
1. some task description
```

*注意：以 `$` 为前缀的行是我们在终端中输入的内容，其他行则是程序的输出。*

你最终的 CLI 不需要与此完全一致，但这大致是我期望的样子。在附加练习部分，我们还将讨论一些可以添加的额外功能，但目前我们先专注于上面展示的三个命令：

- `add` - 向我们的列表中添加新任务
- `list` - 列出所有未完成的任务
- `do` - 将某个任务标记为已完成

为了构建这个工具，我们需要探索几个不同的主题。最值得注意的是，我们需要：

1. 学习如何创建命令行界面（CLI）
2. 与数据库交互。在本练习中我们将使用 BoltDB，以便了解它。
3. 弄清楚如何在不同操作系统上存储数据库文件。这基本上归结为了解用户主目录。
4. 退出码（简要涉及）
5. 可能还有更多。练习完成后我会更新此列表。

你可以按照自己认为合适的方式来解决这个问题，但以下是我推荐的入门顺序。

### 1. 搭建 CLI 骨架

对于构建 CLI，我强烈推荐使用第三方包（库、框架，随你怎么称呼）。你可以在不使用任何库的情况下完成本练习，但你需要自行处理许多边界情况，在这种情况下，我认为最好直接选用一个现有的库。

CLI 库有很多，你可以在这里找到大部分：<https://github.com/avelino/awesome-go#command-line>

在编写本练习的代码时，我打算使用 [spf13/cobra](https://github.com/spf13/cobra)。它不一定比其他库更好，但它是我过去用过的一个库，我知道它能够满足我的需求。

选定库之后，用它创建初始的 `task` 命令，该命令会显示所有子命令，然后为我们上面讨论的每个操作创建桩子命令。这些操作暂时还不需要对数据库做任何实际操作，但我们需要确保用户输入每个命令时都会执行不同的代码。

例如，假设我们将 `task list` 命令定义为运行以下 Go 代码：

```go
fmt.Println("这是一个假的 \"list\" 命令")
```

那么当我们通过 CLI 使用该命令时，应该看到以下内容：

```
$ task list
这是一个假的 "list" 命令
```

在桩化了全部 3 个命令之后，也请尝试研究如何为 `task do` 和 `task add` 命令解析参数。

### 2. 编写 BoltDB 交互代码

在桩化完 CLI 命令之后，尝试编写能够在 BoltDB 数据库中读取、添加和删除数据的代码。你可以在这里找到更多关于使用 Bolt 的信息：<https://github.com/boltdb/bolt>

*注意：我知道很多人声称 `bolt` 已被弃用，但我认为这种说法不准确。相反，我更倾向于将其视为一个稳定的、已完成的项目，不再需要任何活跃开发。话虽如此，CoreOS 团队创建了该库的一个 fork，可以在这里找到：<https://github.com/coreos/bbolt>*

目前，不必担心 bolt 连接的数据库文件存储在哪里。在此阶段，我打算直接使用运行 `task` 命令时所在的目录，因此我会使用大致如下的代码：

```go
db, err := bolt.Open("tasks.db", 0600, nil)
```

稍后你可以深入研究如何安装该应用程序，使其可以在任何位置运行，并且无论我们从哪里运行 CLI，都能持久化我们的任务数据。

### 3. 整合所有组件

最后，将你编写的两部分代码组合起来，使得当有人输入 `task add some task` 时，它会将该任务添加到 boltdb 中。

之后，探索如何配置和安装该应用程序，使其可以在终端的任何目录中运行。这可能需要你研究如何在任何操作系统（Windows、Mac OS、Linux 等）上查找用户的主目录。

如果你愿意，可以自行研究如何确定这一点，但我建议直接使用这个包：<https://github.com/mitchellh/go-homedir>。你可以阅读其代码来了解它的工作原理——它只有 137 行代码——但它应该能帮我们处理不同操作系统之间的各种差异。

之后你需要研究如何在计算机上安装一个二进制文件。我建议首先从 `go install` 命令入手。（*提示：试试 `go install --help` 来了解这个命令的作用。*）这可能是最简单的途径，但也有其他选择（比如手动将二进制文件复制到 `$PATH` 中的某个目录）。

*注意：我猜测很多用户在这一步会遇到与操作系统相关的问题。如果你遇到了，请先查看 [Github issues](https://github.com/gophercises/task/issues?utf8=%E2%9C%93&q=is%3Aissue)，看看是否有与你问题相似的未解决或已解决的问题。我希望能将其作为本练习的一个不错的问答板块。*

如果一切顺利，完成本节后，你应该拥有一个完整安装的用于管理任务的 CLI 工具。

## 附加练习

作为附加练习，我建议完成以下两个新命令：

```
$ task rm 1
你已删除 "review talk proposal" 任务。

$ task completed
你今天完成了以下任务：
- wash the dishes
- clean the car
```

`rm` 命令将删除一个任务而不是将其标记为完成。

`completed` 命令将列出当天完成的所有任务。你可以自行定义时间范围（最近 12 小时、最近 24 小时或同一个日历日期）。

我们 CLI 的第一个版本可以直接从数据库中删除任务，但如果你希望这些功能正常工作，你可能需要对数据库设计做一些调整。我将此作为练习留给你自行尝试，但如果需要帮助，欢迎联系我——<jon@calhoun.io>
