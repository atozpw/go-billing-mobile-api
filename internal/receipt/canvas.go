package receipt

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"sync"

	"github.com/go-pdf/fpdf"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonoitalic"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type receiptCanvas interface {
	ln(h float64)
	image(path string, xMm, yMm, wMm, hMm float64) error
	setFontSize(sizePt float64)
	setFontStyle(style string)
	cell(w, h float64, txt, border string, ln int, align string) error
}

// --- PDF adapter for receiptCanvas ---

type pdfCanvas struct {
	pdf *fpdf.Fpdf
}

func newPDFCanvas(orientation, fontFamily string, fontSize float64) *pdfCanvas {
	pdf := fpdf.New(orientation, "mm", "A5", "")
	pdf.AddPage()
	pdf.SetFont(fontFamily, "", fontSize)
	return &pdfCanvas{pdf: pdf}
}

func (p *pdfCanvas) ln(h float64) {
	p.pdf.Ln(h)
}

func (p *pdfCanvas) image(path string, xMm, yMm, wMm, hMm float64) error {
	p.pdf.Image(path, xMm, yMm, wMm, hMm, false, "", 0, "")
	return p.pdf.Error()
}

func (p *pdfCanvas) setFontSize(sizePt float64) {
	p.pdf.SetFontSize(sizePt)
}

func (p *pdfCanvas) setFontStyle(style string) {
	p.pdf.SetFontStyle(style)
}

func (p *pdfCanvas) cell(w, h float64, txt, border string, ln int, align string) error {
	p.pdf.CellFormat(w, h, txt, border, ln, align, false, 0, "")
	return p.pdf.Error()
}

func (p *pdfCanvas) savePDF(outputPath string) error {
	if err := os.MkdirAll(filepath.Dir(outputPath), os.ModePerm); err != nil {
		return err
	}
	return p.pdf.OutputFileAndClose(outputPath)
}

// --- Image (JPEG) canvas for smallCanvas ---

var (
	monoFontsOnce sync.Once
	monoRegular   *opentype.Font
	monoBold      *opentype.Font
	monoItalic    *opentype.Font
	monoFontErr   error
)

func loadMonoFonts() error {
	monoFontsOnce.Do(func() {
		monoRegular, monoFontErr = opentype.Parse(gomono.TTF)
		if monoFontErr != nil {
			return
		}
		monoBold, monoFontErr = opentype.Parse(gomonobold.TTF)
		if monoFontErr != nil {
			return
		}
		monoItalic, monoFontErr = opentype.Parse(gomonoitalic.TTF)
	})
	return monoFontErr
}

type imageCanvas struct {
	img     *image.RGBA
	dpi     float64
	lMargin float64
	tMargin float64
	cMargin float64
	x       float64
	y       float64
	sizePt  float64
	style   string
	faces   map[string]font.Face
}

func newImageCanvas(widthMm, heightMm, dpi float64) (*imageCanvas, error) {
	if err := loadMonoFonts(); err != nil {
		return nil, err
	}

	wPx := int(math.Round(widthMm * dpi / 25.4))
	hPx := int(math.Round(heightMm * dpi / 25.4))
	img := image.NewRGBA(image.Rect(0, 0, wPx, hPx))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)

	const defaultMarginMm = 28.35 / (72.0 / 25.4) // Matches fpdf default margin (~10.00125mm)

	return &imageCanvas{
		img:     img,
		dpi:     dpi,
		lMargin: defaultMarginMm,
		tMargin: defaultMarginMm,
		cMargin: defaultMarginMm / 10.0,
		x:       defaultMarginMm,
		y:       defaultMarginMm,
		sizePt:  8,
		style:   "",
		faces:   make(map[string]font.Face),
	}, nil
}

func (rc *imageCanvas) close() {
	for _, f := range rc.faces {
		_ = f.Close()
	}
}

func (rc *imageCanvas) mmToPx(mm float64) float64 {
	return mm * rc.dpi / 25.4
}

func (rc *imageCanvas) getFace() (font.Face, error) {
	key := fmt.Sprintf("%s_%.2f", rc.style, rc.sizePt)
	if f, ok := rc.faces[key]; ok {
		return f, nil
	}

	var otFont *opentype.Font
	switch rc.style {
	case "B":
		otFont = monoBold
	case "I":
		otFont = monoItalic
	default:
		otFont = monoRegular
	}

	face, err := opentype.NewFace(otFont, &opentype.FaceOptions{
		Size:    rc.sizePt,
		DPI:     rc.dpi,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, err
	}
	rc.faces[key] = face
	return face, nil
}

func (rc *imageCanvas) ln(h float64) {
	rc.x = rc.lMargin
	rc.y += h
}

func (rc *imageCanvas) setFontSize(sizePt float64) {
	rc.sizePt = sizePt
}

func (rc *imageCanvas) setFontStyle(style string) {
	rc.style = style
}

func (rc *imageCanvas) image(path string, xMm, yMm, wMm, hMm float64) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	srcImg, _, err := image.Decode(f)
	if err != nil {
		return err
	}

	srcBounds := srcImg.Bounds()
	dstW := int(math.Round(rc.mmToPx(wMm)))
	var dstH int
	if hMm == 0 {
		dstH = int(math.Round(float64(dstW) * float64(srcBounds.Dy()) / float64(srcBounds.Dx())))
	} else {
		dstH = int(math.Round(rc.mmToPx(hMm)))
	}

	dstX := int(math.Round(rc.mmToPx(xMm)))
	dstY := int(math.Round(rc.mmToPx(yMm)))
	dstRect := image.Rect(dstX, dstY, dstX+dstW, dstY+dstH)
	xdraw.CatmullRom.Scale(rc.img, dstRect, srcImg, srcBounds, xdraw.Over, nil)
	return nil
}

func (rc *imageCanvas) drawHLine(x1Mm, x2Mm, yMm float64) {
	x1 := int(math.Round(rc.mmToPx(x1Mm)))
	x2 := int(math.Round(rc.mmToPx(x2Mm)))
	y := int(math.Round(rc.mmToPx(yMm)))
	bounds := rc.img.Bounds()
	if y < bounds.Min.Y || y >= bounds.Max.Y {
		return
	}
	for x := x1; x <= x2; x++ {
		if x >= bounds.Min.X && x < bounds.Max.X {
			rc.img.Set(x, y, color.Black)
		}
	}
}

func (rc *imageCanvas) cell(w, h float64, txt, border string, ln int, align string) error {
	if border != "" && h > 0 {
		for _, ch := range border {
			switch ch {
			case 'T':
				rc.drawHLine(rc.x, rc.x+w, rc.y)
			case 'B':
				rc.drawHLine(rc.x, rc.x+w, rc.y+h)
			}
		}
	}

	if txt != "" {
		face, err := rc.getFace()
		if err != nil {
			return err
		}

		textWidthPx := float64(font.MeasureString(face, txt)) / 64.0
		textWidthMm := textWidthPx * 25.4 / rc.dpi

		var dx float64
		switch align {
		case "C":
			dx = (w - textWidthMm) / 2.0
		case "R":
			dx = w - rc.cMargin - textWidthMm
		default:
			dx = rc.cMargin
		}

		fontSizeMm := rc.sizePt * 25.4 / 72.0
		baselineMm := rc.y + 0.5*h + 0.3*fontSizeMm

		d := &font.Drawer{
			Dst:  rc.img,
			Src:  image.NewUniform(color.Black),
			Face: face,
			Dot: fixed.Point26_6{
				X: fixed.I(int(math.Round(rc.mmToPx(rc.x + dx)))),
				Y: fixed.I(int(math.Round(rc.mmToPx(baselineMm)))),
			},
		}
		d.DrawString(txt)
	}

	switch ln {
	case 1:
		rc.x = rc.lMargin
		rc.y += h
	case 2:
		rc.y += h
	default:
		rc.x += w
	}
	return nil
}

func (rc *imageCanvas) saveJPEG(outputPath string, quality int) error {
	if err := os.MkdirAll(filepath.Dir(outputPath), os.ModePerm); err != nil {
		return err
	}
	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	return jpeg.Encode(outFile, rc.img, &jpeg.Options{Quality: quality})
}
