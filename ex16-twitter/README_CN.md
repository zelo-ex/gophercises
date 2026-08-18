# 练习 #16：Twitter 抽奖 CLI

[![exercise status: released](https://img.shields.io/badge/exercise%20status-released-green.svg?style=for-the-badge)](https://gophercises.com/exercises/twitter)

## 练习详情

Twitter 抽奖 CLI 练习大致可以总结为以下 5 个步骤：

1.  创建一个 Twitter 应用
2.  通过 Twitter API 进行身份认证
3.  使用 Twitter API 确定哪些用户转推了某条特定的推文。
4.  打开（或创建）一个文件，其中包含转推了该推文的唯一用户名列表，并用步骤 (2) 中 API 调用返回的新用户更新它。
5.  如果设置了某个 flag 或其他选项来抽取获胜者，则读取完整的唯一用户名列表，抽取一名获胜者并打印出该获胜者的用户名。你也可以添加对抽取多名获胜者的支持。

下面我将针对每个步骤提供一些指导，并解释每个步骤为什么有用。

### 创建一个 Twitter 应用

要创建 Twitter 应用，请前往 <http://apps.twitter.com/>，登录，然后创建一个新应用。

创建应用后，从页面底部获取认证 URL：

|                         |                                             |
|-------------------------|---------------------------------------------|
| 仅应用认证 | https://api.twitter.com/oauth2/token        |
| 请求令牌 URL       | https://api.twitter.com/oauth/request_token |
| 授权 URL           | https://api.twitter.com/oauth/authorize     |
| 访问令牌 URL        | https://api.twitter.com/oauth/access_token  |

最后，前往 "Keys and Access Tokens" 标签页，获取你的 Consumer Key 和 Secret。

|              |                          |
|--------------|--------------------------|
| Consumer Key | `Lx.... your key here`   |
| Consumer Key | `ED... your secret here` |

如果你计划使用需要 Access Token 和 Secret 的第三方库，那么你还需要滚动到 "Keys and Access Tokens" 标签页底部并生成其中一个。这会让应用获得对你个人 Twitter 账户的访问权限（*我猜是这样……*）。在 Gophercises 视频中我们不需要这个，因为我们会使用仅应用认证，但如果你使用的是像 [ChimeraCoder/anaconda](https://github.com/ChimeraCoder/anaconda) 这样的第三方 Twitter 库，我很确定它们需要这些信息。

### 通过 Twitter API 进行身份认证

在确定谁转推了某条特定推文之前，你需要先通过 Twitter API 进行身份认证。Twitter 基本支持两种适用于此场景的认证流程：

1.  [使用 OAuth](https://developer.twitter.com/en/docs/basics/authentication/overview/using-oauth)
2.  [仅应用认证](https://developer.twitter.com/en/docs/basics/authentication/overview/application-only)

我建议使用仅应用认证（2），因为它最适合我们的需求，而且不需要你授权应用访问你的 Twitter 账户。话虽如此，如果你使用的是像 [ChimeraCoder/anaconda](https://github.com/ChimeraCoder/anaconda) 这样的第三方库，可能直接在你的应用设置页面生成一个访问令牌会更简单，并且（*我认为*）它使用的是 OAuth 流程。不过我也不太确定，因为仅应用认证流程在流程末尾也使用了 OAuth 的部分内容。

无论你选择哪种方式，都请按照 Twitter 文档或第三方库的说明操作，直到你能成功发起 API 调用。如果卡住了，可以查看本节对应的视频。

### 使用 Twitter API 确定转推者

获取单条推文转推记录的文档在这里：<https://developer.twitter.com/en/docs/tweets/post-and-engage/api-reference/get-statuses-retweets-id>

在 API 中，推文被称为 "statuses"，这可能会让人困惑，但我们不得不接受这一点。

另外还需要注意的是，该 API 将此端点限制为最近 100 条转推。这意味着，如果我们的 CLI 用于 Twitter 上非常受欢迎的人，我们可能需要相当频繁地请求这个 API 端点才能跟上所有转推的人，而不能只在抽奖结束后运行一次 CLI。

为了应对这一点，我们将创建一个文件来存储所有转推过的唯一用户，并在下一步中把这些信息追加到文件中。现在只需要尝试从 API 返回结果中获取用户名列表——API 端点返回的其他信息基本都可以忽略。

### 持久化转推者的唯一用户名

打开（或创建，如果不存在的话）一个文件，用来存储所有转推过该推文的人的用户名。

从文件中读取用户名列表，然后将其与上一步 API 调用返回的用户合并。

最后，用完整的用户列表更新文件。务必同时包含文件中已有的用户和 API 调用提供的新用户。

这一步是必要的，因为如上一节所述，API 只返回最近 100 条转推。

### 抽取获胜者

默认情况下，你的程序应该只连接 Twitter API 并更新转推该推文的用户列表，但最终你会想要抽取一名获胜者。

在这一步中添加一个 flag 或其他方式，让用户指定他们想要抽取获胜者。当设置了该值时，从唯一转推者列表中抽取一名获胜者。

是先更新列表再抽取获胜者，还是直接从文件中抽取获胜者，由你自己决定。我会最后再更新一次列表，然后抽取获胜者，但这只是细微差别，你也许不想这么做。

如果你想更进一步，可以添加一种方式，让程序用户能够指定他们想要多少名获胜者，并在不重复的情况下抽取恰好那么多名获胜者。

## 加分项

一些加分想法：

1. 将你的代码封装成一个不错的 API 客户端，可以作为独立的包使用，然后再添加对更多 Twitter API 端点的支持。
2. 使用定时器，让你的程序每隔 `X` 分钟自动轮询 Twitter API 以获取更新的用户列表，然后在经过设定的时间段（`Y` 分钟/小时/天）后自动抽取获胜者。这样你只需运行一次程序就可以走开，而不必每隔几分钟手动运行一次。
