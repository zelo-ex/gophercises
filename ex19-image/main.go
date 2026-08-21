package main

import (
	"bufio"
	"log"
	"os"

	svg "github.com/ajstarks/svgo"
)

func errHandler(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	// // PNG images, pixel by pixel
	// data := []int{10, 33, 73, 64}

	// w, h := len(data)*50+50, 100
	// rect := image.Rect(0, 0, w, h)
	// img := image.NewRGBA(rect)

	// outFile, err := os.Create("shape.png")
	// defer func() {
	// 	errHandler(outFile.Close())
	// }()
	// errHandler(err)

	// for x := 0; x < img.Bounds().Dx(); x++ {
	// 	for y := 0; y < img.Bounds().Dy(); y++ {
	// 		img.Set(x, y, color.White)
	// 	}
	// }

	// for idx, pf := range data {
	// 	for x := idx*60 + 5; x < (idx+1)*60-5; x++ {
	// 		for y := 100; y >= h-pf; y-- {
	// 			img.Set(x, y, color.Black)
	// 		}
	// 	}
	// }

	// b := bufio.NewWriter(outFile)
	// errHandler(png.Encode(b, img))
	// errHandler(b.Flush())

	// // PNG images with the draw package
	// data := []int{10, 33, 73, 64}

	// w, h := len(data)*50+50, 100
	// rect := image.Rect(0, 0, w, h)
	// img := image.NewRGBA(rect)

	// outFile, err := os.Create("shape.png")
	// defer func() {
	// 	errHandler(outFile.Close())
	// }()
	// errHandler(err)

	// draw.Draw(img, img.Bounds(), &image.Uniform{color.White},
	// 	image.Point{}, draw.Src)

	// for idx, pf := range data {
	// 	draw.Draw(img, image.Rect(idx*60+5, 100, (idx+1)*60-5, h-pf),
	// 		&image.Uniform{color.Black}, image.Point{}, draw.Src)
	// }

	// b := bufio.NewWriter(outFile)
	// errHandler(png.Encode(b, img))
	// errHandler(b.Flush())

	// SVG images with svgo
	months := []int{237, 250, 138, 120, 90, 55, 44, 76, 0, 0, 0, 0}
	monthsName := []string{
		"Jan", "Feb", "Mar", "Apr", "May", "Jun",
		"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
	}
	width, height := 730, 300
	textY, overY, axisY := 276, 78, 250
	_ = textY

	outFile, err := os.Create("shape.svg")
	defer func() {
		errHandler(outFile.Close())
	}()
	errHandler(err)

	b := bufio.NewWriter(outFile)

	canvas := svg.New(b)
	canvas.Start(width, height)
	canvas.Rect(0, 0, width, height, "fill:white")
	for idx, h := range months {
		canvas.Rect(idx*60+10, 250-h, 50, h, "fill:rgb(77,200,232)")
		canvas.Text(idx*60+35, 276, monthsName[idx],
			"font-size:14pt;fill:rgb(150, 150, 150);text-anchor:middle")
	}
	canvas.Line(0, overY, width, overY,
		"stroke: rgb(255,100,100); opacity: 0.8; stroke-width: 2px")
	canvas.Rect(0, 0, width, overY,
		"fill:rgb(255, 100, 100); opacity: 0.1")
	canvas.Line(0, axisY, width, axisY,
		"stroke: rgb(150, 150, 150); stroke-width:2")
	canvas.End()

	errHandler(b.Flush())
}
