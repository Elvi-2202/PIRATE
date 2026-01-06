package pdf

import (
	"os"
	"path/filepath"
	"strings"
	"MyGeneratorPrime/pirate"
	"github.com/jung-kurt/gofpdf"
)

type PdfSaver struct {
	OutputDir string
}

func New(outputDir string) (*PdfSaver, error) {
	if _, err := os.Stat(outputDir); os.IsNotExist(err) {
		err = os.MkdirAll(outputDir, 0755)
		if err != nil {
			return nil, err
		}
	}
	return &PdfSaver{OutputDir: outputDir}, nil
}

func (ps *PdfSaver) Save(p *pirate.Pirate) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	pdf.ImageOptions("wantedVierge.jpg", 0, 0, 210, 297, false, gofpdf.ImageOptions{ImageType: "JPG", ReadDpi: true}, 0, "")

	pdf.ImageOptions(p.Img, 22, 65, 166, 121, false, gofpdf.ImageOptions{ImageType: "JPG", ReadDpi: true}, 0, "")

	pdf.SetFont("Times", "B", 40)
	pdf.SetTextColor(60, 40, 30)
	
	cleanName := strings.ReplaceAll(p.Name, "·", " ")
	
	pdf.SetY(216)
	pdf.CellFormat(0, 15, cleanName, "0", 1, "C", false, 0, "")

	pdf.SetFont("Helvetica", "B", 35)
	pdf.SetTextColor(60, 40, 30)
	pdf.SetY(251)
	
	currentX := 45.0
	spacing := 10.5
	fullPrime := p.Prime + "-"

	for _, char := range fullPrime {
		pdf.SetX(currentX)
		pdf.CellFormat(10, 10, string(char), "0", 0, "L", false, 0, "")
		currentX += spacing
	}

	path := filepath.Join(ps.OutputDir, p.Name+".pdf")
	return pdf.OutputFileAndClose(path)
}