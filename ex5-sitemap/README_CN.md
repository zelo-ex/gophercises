# 练习 #5：站点地图构建器

[![练习状态：已发布](https://img.shields.io/badge/exercise%20status-released-green.svg?style=for-the-badge)](https://gophercises.com/exercises/sitemap)

## 练习详情

站点地图（sitemap）本质上是特定域名下所有页面的总览图。搜索引擎和其他工具使用它们来了解你域名下的所有页面。

构建站点地图的一种方法是：首先访问网站的根页面，列出该页面中所有指向同一域名下页面的链接。例如，在 `calhoun.io` 上，你可能会找到一个指向 `calhoun.io/hire-me/` 的链接以及其他若干链接。

创建链接列表后，你可以逐个访问这些链接，并将任何新发现的链接添加到列表中。通过不断重复这一步骤，你最终将访问到该域名下所有能够从根页面通过链接到达的页面。

在本练习中，你的目标是构建一个如上所述的站点地图构建器。最终用户运行程序时，会提供一个 URL（**提示——请使用 flag 或命令行参数来接收！**），你将以此作为起点开始处理。

一旦确定了站点的所有页面，你的站点地图构建器应按如下 XML 格式输出数据：

```xml
<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url>
    <loc>http://www.example.com/</loc>
  </url>
  <url>
    <loc>http://www.example.com/dogs</loc>
  </url>
</urlset>
```

*注意：这应与[标准站点地图协议](https://www.sitemaps.org/index.html)一致*

其中每个页面列在各自的 `<url>` 标签内，并在其中包含 `<loc>` 标签。

为了完成本练习，我强烈建议先完成[链接解析器练习](https://github.com/gophercises/link)，并使用其中创建的包来解析 HTML 页面中的链接。

在此基础上，你可能需要找出一种方法来判断链接是指向同一域名还是不同域名。如果指向不同域名，我们不应将其纳入站点地图构建器；如果指向同一域名，则应该纳入。请记住，指向同一域名的链接可以是 `/just-the-path` 格式，也可以是 `https://domain.com/with-domain` 格式，但两者都指向同一域名。

### 注意事项

**1. 注意链接可能会形成循环。**

也就是说，页面 `abc.com` 可能链接到页面 `abc.com/about`，然后关于页面又链接回首页（`abc.com`）。这些循环也可能跨越多个页面，例如：

```
/about -> /contact
/contact -> /pricing
/pricing -> /testimonials
/testimonials -> /about
```

这个循环需要经过 4 次链接才能回到起点，但循环确实存在。

记住这一点很重要，因为你不希望程序陷入无限循环，反复访问相同的几个页面。如果你遇到这个问题，附加练习可能有助于暂时缓解，但我们将在本练习的录屏中讲解如何彻底避免这种情况。


**2. 以下包会很有帮助……**

- [net/http](https://golang.org/pkg/net/http/) —— 用于向站点地图中的每个页面发起 GET 请求并获取页面上的 HTML
- [github.com/gophercises/link](https://github.com/gophercises/link) 的 `solution` 分支 —— 由于该分支没有合并到 master，你无法通过 `go get` 获取此包，但如果你在本地完成了该练习，可以在本练习中使用其中的代码。如果这让你感到困惑或遇到问题，请随时联系我，我会帮你解决！<jon@calhoun.io>
- [encoding/xml](https://golang.org/pkg/encoding/xml/) —— 用于最后输出 XML 结果
- [flag](https://golang.org/pkg/flag/) —— 用于解析用户提供的命令行参数，如网站域名

我可能漏掉了一些包，所以如果你使用了其他包也完全不用担心。这只是我在为录屏编写代码时预计会用到的包的粗略列表 😁

## 附加练习

作为附加练习，你还可以添加一个 `depth` 标志，用于定义构建站点地图时跟踪链接的最大深度。例如，如果最大深度为 3，链接关系如下：

```
a->b->c->d
```

那么你的站点地图构建器不会访问或包含 `d`，因为需要跟踪超过 3 个链接才能到达该页面。

另一方面，如果页面的链接关系如下：

```
a->b->c->d
b->d
```

其中从页面 `b` 也有一条链接指向页面 `d`，那么你的站点地图构建器应该包含 `d`，因为它可以通过 3 个链接到达。

*提示——我发现使用 BFS（[广度优先搜索](https://en.wikipedia.org/wiki/Breadth-first_search)）是实现此附加练习的最佳方式，可以避免额外工作，但这并非必须，你也可以不使用 BFS 得出可行的解决方案。*
