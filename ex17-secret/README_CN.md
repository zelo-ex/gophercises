# 练习 #17：Secrets CLI 与 API

[![exercise status: released](https://img.shields.io/badge/exercise%20status-released-green.svg?style=for-the-badge)](https://gophercises.com/exercises/secret)

## 练习详情

创建一个包，用于将密钥（例如 API 密钥之类的东西）存储在加密文件中。然后再创建一个 CLI，使得通过命令行也能设置和获取这些密钥。

*CLI 基本上应该只是对你所创建的 `secret` 包的一个封装，它使用你家目录下的一个密钥文件。关于如何创建 CLI 或在不同操作系统上查找家目录的更多信息，请参阅 [task 练习](https://gophercises.com/exercises/task)。*

开发者使用最终版 `secret` 包的方式应该大致如下：

```go
v := secret.FileVault("encoding-key", "path/to/file")
err := v.Set("key-name", "key-value")
value, err := v.Get("key-name")
fmt.Println(value) // "key-value"
```

从外部看，这个包会相当简单，但在幕后，调用 `v.Get` 应该读取并解密所提供的文件，然后输出对应 key 的值。类似地，`v.Set` 应该让你的代码打开所提供的文件、解密它、设置一个新的密钥 key/value 对，然后再次以加密方式保存该文件。

密码学很容易出错，因此在 `p1` 分支中，我提供了一个 `encrypt` 包，其中包含 `Encrypt` 和 `Decrypt` 函数，可以用来为你加密和解密字符串。如果你愿意，可以直接跳到那个分支复制代码，这样就不必编写应用程序中的这一特定部分了。

*本练习中使用的加密代码主要基于标准库中的 [CFB Encrypter](https://golang.org/pkg/crypto/cipher/#NewCFBEncrypter) 和 [CFB Decrypter](https://golang.org/pkg/crypto/cipher/#NewCFBDecrypter) 示例。*

CLI 的用法最终大概会是这样：

```bash
$ secret set twitter_api_key "some value here" -k "your-encoding-key"
# Value set!
secret get twitter_api_key -k "your-encoding-key"
# "some value here"
```

你可以通过 flag 提供密钥，也可以让程序通过环境变量读取它。这个选择由你决定。

### Readers 和 Writers

在视频演示中，我们还会讲解如何使用 [cipher.StreamReader](https://golang.org/pkg/crypto/cipher/#StreamReader) 和 [cipher.StreamWriter](https://golang.org/pkg/crypto/cipher/#StreamWriter)，它们非常酷，因为它们允许我们直接用密码器包裹任意 reader 和 writer，从而自动加密和解密写入 writer 或从 reader 读取的数据。这意味着我们的其余代码甚至不必考虑文件中的数据是加密的这一事实——它可以像平常一样使用 reader，通过接口串联（interface chaining）我们把这种复杂性隐藏了起来。

如果你自己编写这部分代码，我强烈建议去看看后面的视频，了解这一切是如何运作的。接口串联是我认为 Go 中最酷的特性之一 😀

## 附加题

添加列出所有已存储了密钥值的 key 的功能，以及一种删除 key/value 对的方法。
