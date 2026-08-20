# 练习 #18：图片转换器（Image Transformer）

[![exercise status: released](https://img.shields.io/badge/exercise%20status-released-green.svg?style=for-the-badge)](https://gophercises.com/exercises/transform)

## 练习详情

创建一个 Web 服务器，用户可以上传一张图片，然后通过 [primitive](https://github.com/fogleman/primitive) 命令行的各种选项，引导用户完成一个选择过程。

例如，用户上传一张图片后，会看到使用几种不同模式生成的输出：

```
mode: 0=combo, 1=triangle, 2=rect, 3=ellipse, 4=circle, 5=rotatedrect, 6=beziers, 7=rotatedellipse, 8=polygon
```

用户随后可以选择自己喜欢的模式对应的图片，此时 Web 服务器会认为用户偏好该模式，并基于该模式提供新的选项，同时引入另一个变量，例如形状数量（`n` 标志）。这时服务器可能会输出 6 个样例，每个样例在原始图片上使用所选模式、但 `n` 值各不相同，用户可以选择他们偏好的那一个。

虽然 primitive 的选项不算特别多，但也足以像上面描述的那样设计出 2-3 个步骤。当所有设置都选定之后，你可以用这些设置生成大约 4 张图片，让用户从中挑选最喜欢的一张并下载。

### 注意事项与建议

**使用 `os/exec` 包**

你应该通过命令行与 [primitive](https://github.com/fogleman/primitive) 交互，这样就能练习使用 [os/exec](https://golang.org/pkg/os/exec/) 包、临时文件等。你并非必须这样做（*显然！*），但我选择这个练习的原因，就是想给你一个使用这些包和工具的机会。

**先让它跑起来，再逐步优化**

你的第一版程序很可能会生成大量永远不会被删除或清理的图片。一开始不必担心这个问题，先把代码跑通就行。

一旦程序可以正常工作，再想想如何管理图片的清理。例如，你可以在内存中维护一份已创建图片的列表，并记录每张图片应该被删除的时间（比如创建后 5 分钟？）。或者，你也可以练习使用数据库，把这些信息存储到数据库中。

我大概会采用内存方案，并根据图片是否被选中来设置定时器。例如，我可以让所有图片一开始都有一个 5 分钟的删除计时器，但如果用户选择了 `circle` 形状的图片，我就把它的计时器延长 15 分钟，因为这是用户偏好的那张。我可以在应用的每一步都这样做——给被选中的图片增加存活时间，并确保所有未被选中的图片都设置为 5 分钟后删除。

## 附加题

作为附加练习，请添加对更多图片转换选项的支持。例如，[legoizer](https://github.com/esimov/legoizer) 转换就非常有趣，它能让图片看起来像是印在乐高积木上。你还可以编写一个自定义服务，把图片转换为纯黑白（不是灰度），这样它就可以打印在诸如 [Zebra 标签打印机](https://www.zebra.com/us/en/products/printers.html) 之类的设备上。
