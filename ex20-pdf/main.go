package main

import (
	"fmt"
	"log"

	"github.com/jung-kurt/gofpdf"
)

func errHandler(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	// // Creating a PDF invoice
	// titleSize := 16
	// bodySize := 12
	// tableAlign := []string{"L", "R", "R", "R"}
	// tableHeader := []string{
	// 	"Description",
	// 	"Price Per Unit",
	// 	"Quantity",
	// 	"Amount",
	// }
	// tableBody := []struct {
	// 	UnitName       string
	// 	PricePerUnit   int
	// 	UnitsPurchased int
	// }{
	// 	{
	// 		UnitName:       "2x6 Lumber - 8'",
	// 		PricePerUnit:   375,
	// 		UnitsPurchased: 220,
	// 	}, {
	// 		UnitName:       "2x6 Lumber - 10'",
	// 		PricePerUnit:   555,
	// 		UnitsPurchased: 18,
	// 	}, {
	// 		UnitName:       "2x4 Lumber - 8'",
	// 		PricePerUnit:   299,
	// 		UnitsPurchased: 80,
	// 	}, {
	// 		UnitName:       "Drywall Sheet",
	// 		PricePerUnit:   822,
	// 		UnitsPurchased: 50,
	// 	}, {
	// 		UnitName:       "Paint",
	// 		PricePerUnit:   1455,
	// 		UnitsPurchased: 3,
	// 	}, {
	// 		UnitName:       "Some item with a super long unit name to test our word wrappage",
	// 		PricePerUnit:   999,
	// 		UnitsPurchased: 22,
	// 	},
	// }

	// pdf := gofpdf.New(
	// 	gofpdf.OrientationPortrait,
	// 	gofpdf.UnitMillimeter,
	// 	gofpdf.PageSizeA4,
	// 	"",
	// )

	// pdf.SetMargins(0, 0, 0)
	// w, h := pdf.GetPageSize()
	// fmt.Printf("width=%v, height=%v\n", w, h)
	// pdf.AddPage()

	// pdf.MoveTo(0, 0)
	// pdf.SetFillColor(100, 64, 80)
	// pdf.Polygon([]gofpdf.PointType{
	// 	{X: 0, Y: 0},
	// 	{X: w, Y: 0},
	// 	{X: w, Y: float64(titleSize)*1.5 + 1},
	// 	{X: 0, Y: float64(titleSize)*1.5 - 1},
	// }, "F")

	// pdf.SetFillColor(255, 255, 255)
	// pdf.SetFont("Arial", "B", float64(titleSize)*2)
	// pdf.SetTextColor(255, 255, 255)
	// pdf.CellFormat(w/3, float64(titleSize)*1.5, "INVOICE",
	// 	"0", 0, "C", false, 0, "")
	// pdf.ImageOptions("images/hit.png",
	// 	w-float64(titleSize)*2.5, pdf.GetY(),
	// 	float64(titleSize)*1.5, 0,
	// 	false, gofpdf.ImageOptions{
	// 		ReadDpi: true,
	// 	}, 0, "")
	// pdf.Ln(float64(titleSize) * 3)

	// colWidths := []float64{w / 2, w / 6, w / 6, w / 6}

	// pdf.SetTextColor(128, 128, 128)
	// pdf.SetFont("Arial", "B", float64(bodySize))
	// for i, h := range tableHeader {
	// 	pdf.CellFormat(colWidths[i], float64(bodySize)*1.2, h,
	// 		"B", 0, tableAlign[i], false, 0, "")
	// }
	// pdf.Ln(float64(bodySize) * 1.2)

	// pdf.SetTextColor(0, 0, 0)
	// pdf.SetFont("Arial", "", float64(bodySize))
	// subtotal := 0.0
	// for _, row := range tableBody {
	// 	subtotal += float64(row.PricePerUnit) *
	// 		float64(row.UnitsPurchased) / 100.0
	// 	rows := []string{
	// 		row.UnitName,
	// 		strconv.FormatFloat(
	// 			float64(row.PricePerUnit)/100.0, 'f', 2, 64),
	// 		strconv.Itoa(row.UnitsPurchased),
	// 		strconv.FormatFloat(
	// 			subtotal, 'f', 2, 64),
	// 	}
	// 	controlHeight := float64(bodySize) * 1.2
	// 	for i, col := range colWidths {
	// 		x, y := pdf.GetXY()
	// 		pdf.MultiCell(col, controlHeight, rows[i],
	// 			"B", tableAlign[i], false)
	// 		controlHeight = pdf.GetY() - y
	// 		pdf.SetXY(x+col, y)
	// 	}
	// 	pdf.Ln(float64(bodySize) * 1.2)
	// }
	// pdf.Ln(float64(bodySize) * 2)
	// pdf.SetTextColor(128, 128, 128)
	// pdf.CellFormat(w/4*3, float64(bodySize)*1.2,
	// 	"Subtotal",
	// 	"0", 0, "R", false, 0, "")
	// pdf.SetTextColor(0, 0, 0)
	// pdf.CellFormat(w/4, float64(bodySize)*1.2,
	// 	"$"+strconv.FormatFloat(subtotal, 'f', 2, 64),
	// 	"0", 0, "R", false, 0, "")

	// err := pdf.OutputFileAndClose("p1.pdf")
	// errHandler(err)

	// Course Completion Certificate
	fontSize := []float64{
		48.00,
		24.00,
		12.00,
	}

	pdf := gofpdf.New(
		gofpdf.OrientationLandscape,
		gofpdf.UnitMillimeter,
		gofpdf.PageSizeA4,
		"",
	)

	pdf.SetMargins(0, 0, 0)
	w, h := pdf.GetPageSize()
	fmt.Printf("width=%v, height=%v\n", w, h)
	pdf.AddPage()

	pdf.MoveTo(0, 0)
	pdf.SetFillColor(121, 86, 101)
	pdf.Polygon([]gofpdf.PointType{
		{X: 0, Y: 0},
		{X: 0, Y: h / 8},
		{X: w, Y: 0},
	}, "F")
	pdf.Polygon([]gofpdf.PointType{
		{X: w, Y: h},
		{X: w, Y: h - h/8},
		{X: 0, Y: h},
	}, "F")

	pdf.SetFillColor(101, 63, 81)
	pdf.Polygon([]gofpdf.PointType{
		{X: 0, Y: 0},
		{X: w, Y: h / 8},
		{X: w, Y: 0},
	}, "F")
	pdf.Polygon([]gofpdf.PointType{
		{X: w, Y: h},
		{X: 0, Y: h - h/8},
		{X: 0, Y: h},
	}, "F")

	pdf.SetFont("Times", "B", fontSize[0])
	pdf.SetXY(0, h/8)
	pdf.CellFormat(w, fontSize[0], "Certificate of Completion",
		"", 0, "CM", false, 0, "")

	pdf.Ln(fontSize[0] * 0.8)
	pdf.SetFont("Arial", "", fontSize[1])
	pdf.CellFormat(w, fontSize[1], "This certificate is awarded to",
		"", 0, "CM", false, 0, "")

	pdf.Ln(fontSize[2])
	pdf.SetFont("Times", "", fontSize[0])
	pdf.CellFormat(w, fontSize[0], "zal-dev",
		"", 0, "CM", false, 0, "")

	pdf.Ln(fontSize[0] * 0.9)
	pdf.SetFont("Arial", "", fontSize[1])
	pdf.MultiCell(w, fontSize[2],
		"For successfully completing all twenty "+
			"programming exercises in the\n"+
			"Gophercises Go programming cource.",
		"", "CM", false)

	y := pdf.GetY() + 4.0
	picWidth := 36.0

	pdf.ImageOptions("images/hit.png",
		(w-picWidth)/2, y,
		picWidth, 0,
		false, gofpdf.ImageOptions{
			ReadDpi: true,
		}, 0, "")

	pdf.SetXY(picWidth/2, y+8.0)

	pdf.SetFont("Arial", "", fontSize[2]*1.5)
	pdf.SetTextColor(128, 128, 128)
	pdf.CellFormat(w/2-picWidth*1.5, fontSize[2], "08/23/26",
		"B", 2, "CM", false, 0, "")

	pdf.SetFont("Arial", "", fontSize[2])
	pdf.SetTextColor(128, 128, 128)
	pdf.CellFormat(w/2-picWidth*1.5, fontSize[2], "Date",
		"", 2, "CM", false, 0, "")

	pdf.SetXY(w/2+picWidth, y+8.0)

	pdf.SetFont("Arial", "", fontSize[2]*1.5)
	pdf.SetTextColor(128, 128, 128)
	pdf.CellFormat(w/2-picWidth*1.5, fontSize[2], "Jonathan Calhoun",
		"B", 2, "CM", false, 0, "")

	pdf.SetFont("Arial", "", fontSize[2])
	pdf.SetTextColor(128, 128, 128)
	pdf.CellFormat(w/2-picWidth*1.5, fontSize[2], "Instructor",
		"", 2, "CM", false, 0, "")

	err := pdf.OutputFileAndClose("p2.pdf")
	errHandler(err)
}
