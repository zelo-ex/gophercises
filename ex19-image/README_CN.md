# 练习 #19：构建图像

[![exercise status: released](https://img.shields.io/badge/exercise%20status-released-green.svg?style=for-the-badge)](https://gophercises.com/exercises/image)

## 练习详情

本练习的基本目标是学习使用 Go 创建图像。为此，我们将探索几个不同的包以及几种不同的图像格式。

### PNG 图像，逐像素创建

首先，我们将使用标准库中的 [image](https://golang.org/pkg/image/) 包来创建几乎任何你想要的图像。我将使用一个介于 0 到 100 之间的整数数据切片来创建一些条形图，如下所示：

```go
data := []int{10, 33, 73, 64}
```

### 使用 draw 包创建 PNG 图像

Go 还为我们提供了 [image/draw](https://golang.org/pkg/image/draw/) 包，它的用途相当广泛。试着用它来重新创建你在上一个练习步骤中制作的一些图像。

### 使用 svgo 创建 SVG 图像

与 PNG 相比，SVG 有一些非常棒的优势。首先，我们可以不再纠结于像素，而是开始使用矩形、线条、文本等元素来工作。我们还可以创建可以无限缩放而不损失质量的图像。

[Anthony Starks](https://twitter.com/ajstarks) 创建了一个很棒的 Go 库，用于构建 SVG 图像，名为 [svgo](https://github.com/ajstarks/svgo)。试着用它来重新创建你在前两个步骤中创建的一些图像，但这一次尝试对它们进行改进。也许可以添加一些字体标签，或者其他一些用 `image` 包实现起来稍微棘手的东西。

我们即将创建的图像的 PNG 版本可以在本仓库的 `demo.svg` 文件中找到，下面以 PNG 格式展示。

![A demo of the image we will be creating in the "image" exercise.](https://raw.githubusercontent.com/gophercises/image/master/demo.png)


### 备注与建议

**使用 `svgdef` 文件来学习 svgo**

人们说一图胜千言；在这种情况下，我怀疑它胜过更多。除了出色的文档之外，`svgo` 还提供了一张图片，展示每个函数调用可以创建哪些类型的形状和线条。我们无需反复试验，只需浏览这张图片就能快速找出符合我们需求的内容。你可以在仓库中找到该图片，或者在这里查看：<https://raw.githubusercontent.com/ajstarks/svgo/master/svgdef.png>

**使用 `rsvg-convert` 之类的工具将 SVG 转换为 PNG**

如果你最终需要 PNG 格式的结果，可以使用 `rsvg-convert` 之类的工具将 SVG 转换为 PNG。


**SVGo 示例重构**

@ajstarks 在这里提供了一个使用 SVGo 的示例重构：<https://gist.github.com/ajstarks/8b1c24545264c20625073faa5e079a59>
该重构展示了如何调整条形图的宽度和间距。此外，还添加了变量，让你可以调整图表的各个方面，并提高了可读性。（感谢 Anthony！）
