# 练习 #20: 构建 PDF

[![练习状态：已发布](https://img.shields.io/badge/exercise%20status-released-green.svg?style=for-the-badge)](https://gophercises.com/exercises/pdf)

## 练习详情

这个练习有两个目标。

1. 根据某个虚构客户最近交易的数据，创建一张 PDF 发票
2. 为 Gophercises 生成一张课程结业证书，并加上你的名字！

*哇，什么？！？* 没错，你没看错。很多课程会给你一张课程结业证书。而这个练习教你亲手生成它！很棒，对吧？😎

**注意：** *创建 PDF 的设计部分可能要花不少时间，所以如果这个练习花上几个小时才能把那些细节都做好，也别气馁。*

### 创建 PDF 发票

给定如下数据，生成一张 PDF 发票。

```go
data := []struct {
  UnitName       string
  PricePerUnit   int
  UnitsPurchased int
}{
  {
    UnitName:       "2x6 Lumber - 8'",
    PricePerUnit:   375, // 单位：美分
    UnitsPurchased: 220,
  }, {
    UnitName:       "Drywall Sheet",
    PricePerUnit:   822, // 单位：美分
    UnitsPurchased: 50,
  }, {
    UnitName:       "Paint",
    PricePerUnit:   1455, // 单位：美分
    UnitsPurchased: 3,
  },
}
```

发票看起来应该类似下面这张图片，但你可以随意加入一些个性化的点缀，或按你的想法进行调整。

![发票 PDF 截图](https://raw.githubusercontent.com/gophercises/pdf/master/images/invoice.jpg)

一开始你未必能把所有内容都做成动态的，但一旦代码跑通了，就试着清理它，让它在数据变化时更容易生成动态发票。你甚至可以尝试想出一种支持多页的方式。



### 课程结业证书

创建一张课程结业证书，并动态插入你的名字。下面是我们将在视频中创建的那张证书的大致示例。

![课程结业证书 PDF 截图](https://raw.githubusercontent.com/gophercises/pdf/master/images/cert.jpg)


### 注意事项

**图片（比如跳跃的 gopher）位于 `images` 目录中。**

**我将使用 `gofpdf` 包**

你可以在这里找到它：<https://github.com/jung-kurt/gofpdf>

文档在 godoc 上：<https://godoc.org/github.com/jung-kurt/gofpdf>

这个库可能需要一些时间才能上手，尤其是像对齐（alignment）、填充（fill）之类的字符串参数。选择用哪个函数来处理文本等也会让人困惑，因为每个函数各有利弊。多试验一下，试着让*某些东西*先跑起来 🙂



## 加分项

让发票和课程结业证书看起来更好看，并让发票支持多页数据。
