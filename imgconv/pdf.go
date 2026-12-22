// MFP - Miulti-Function Printers and scanners toolkit
// Abstract definition for printer and scanner interfaces
//
// Copyright (C) 2024 and up by Alexander Pevzner (pzz@apevzner.com)
// See LICENSE for license terms and conditions
//
// PDF encoder

// TODO:
// 1. Multi page pdf conversion:
// 		a. Introduce pdfPage.
// 		b. Implement FinishPage().
// 		c. Refactor Close() to generate objects dynamically.
// 		d. Generate dynamic /Kids and /Count.
// 		e. Generate dynamic xref offsets.
// 2. Clickable links
// 3. Markup annotations
// 4. Selectable/Searchable texts

package imgconv

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image/color"
	"io"
)

type pdfWriter struct {
	w      io.Writer
	wid    int
	hei    int
	model  color.Model
	buf    bytes.Buffer
	rowBuf []byte
	zw     *zlib.Writer
	rows   int
	closed bool
}

// NewPDFWriter creates a new encoder that creates a single page pdf containing the image into the supplied io.Writer
func NewPDFWriter(w io.Writer, wid int, hei int, model color.Model) (Encoder, error) {
	if wid <= 0 || hei <= 0 {
		return nil, fmt.Errorf("imgconv: Invalid image size %dx%d", wid, hei)
	}

	pw := &pdfWriter{
		w:     w,
		wid:   wid,
		hei:   hei,
		model: model,
	}

	if model == color.GrayModel {
		pw.rowBuf = make([]byte, wid)
	} else {
		pw.rowBuf = make([]byte, wid*3)
	}

	pw.zw = zlib.NewWriter(&pw.buf)

	return pw, nil
}

// MIMEType returns the MIME type of the encoded document.
func (pw *pdfWriter) MIMEType() string {
	return MIMETypePDF
}

// ColorModel returns the [color.Model] of image being written.
func (pw *pdfWriter) ColorModel() color.Model {
	return pw.model
}

// Size returns the image size.
func (pw *pdfWriter) Size() (wid, hei int) {
	return pw.wid, pw.hei
}

// Write writes the next image
func (pw *pdfWriter) Write(row Row) error {
	if pw.closed {
		return fmt.Errorf("imgconv: write to closed PDF writer")
	}
	if pw.rows >= pw.hei {
		return fmt.Errorf("imgconv: too many rows written")
	}
	if row.Width() < pw.wid {
		return fmt.Errorf("imgconv: row width %d is less than image width %d",
			row.Width(), pw.wid)
	}

	if pw.model == color.GrayModel {
		if r, ok := row.(RowGray8); ok {
			for x := 0; x < pw.wid; x++ {
				pw.rowBuf[x] = r[x].Y
			}
		} else {
			for x := 0; x < pw.wid; x++ {
				c := color.GrayModel.Convert(row.At(x)).(color.Gray)
				pw.rowBuf[x] = c.Y
			}
		}
	} else {
		if r, ok := row.(RowRGBA32); ok {
			for x := 0; x < pw.wid; x++ {
				c := r[x]
				pw.rowBuf[x*3+0] = c.R
				pw.rowBuf[x*3+1] = c.G
				pw.rowBuf[x*3+2] = c.B
			}
		} else {
			for x := 0; x < pw.wid; x++ {
				c := color.RGBAModel.Convert(row.At(x)).(color.RGBA)
				pw.rowBuf[x*3+0] = c.R
				pw.rowBuf[x*3+1] = c.G
				pw.rowBuf[x*3+2] = c.B
			}
		}
	}

	if _, err := pw.zw.Write(pw.rowBuf); err != nil {
		return err
	}

	pw.rows++
	return nil
}

// Flushes the buffered image data, writes the PDF structure and closes the writer.
func (pw *pdfWriter) Close() error {
	if pw.closed {
		return nil
	}
	pw.closed = true

	if err := pw.zw.Close(); err != nil {
		return err
	}

	// Track bytes written for the xref table.
	var offset int
	writeStr := func(s string) error {
		n, err := io.WriteString(pw.w, s)
		offset += n
		return err
	}

	if err := writeStr("%PDF-1.4\n"); err != nil {
		return err
	}

	offsets := make([]int, 6) // 1-indexed

	// 1: Catalog
	offsets[1] = offset
	if err := writeStr("1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n"); err != nil {
		return err
	}

	// 2: Pages
	offsets[2] = offset
	if err := writeStr("2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n"); err != nil {
		return err
	}

	// 3: Page
	offsets[3] = offset
	pageObj := fmt.Sprintf(
		"3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %d %d] "+
			"/Resources << /XObject << /Im0 4 0 R >> >> /Contents 5 0 R >>\nendobj\n",
		pw.wid, pw.hei,
	)
	if err := writeStr(pageObj); err != nil {
		return err
	}

	// 4: Image XObject
	cs := "/DeviceRGB"
	if pw.model == color.GrayModel {
		cs = "/DeviceGray"
	}
	imgData := pw.buf.Bytes()
	offsets[4] = offset
	imgHeader := fmt.Sprintf(
		"4 0 obj\n<< /Type /XObject /Subtype /Image /Width %d /Height %d "+
			"/ColorSpace %s /BitsPerComponent 8 /Filter /FlateDecode /Length %d >>\nstream\n",
		pw.wid, pw.hei, cs, len(imgData),
	)
	if err := writeStr(imgHeader); err != nil {
		return err
	}
	n, err := pw.w.Write(imgData)
	offset += n
	if err != nil {
		return err
	}
	if err := writeStr("\nendstream\nendobj\n"); err != nil {
		return err
	}

	// 5: Content Stream
	content := fmt.Sprintf("q\n%d 0 0 %d 0 0 cm\n/Im0 Do\nQ\n", pw.wid, pw.hei)
	offsets[5] = offset
	contentObj := fmt.Sprintf(
		"5 0 obj\n<< /Length %d >>\nstream\n%sendstream\nendobj\n",
		len(content), content,
	)
	if err := writeStr(contentObj); err != nil {
		return err
	}

	// xref table
	xrefOffset := offset
	if err := writeStr("xref\n0 6\n0000000000 65535 f \n"); err != nil {
		return err
	}
	for i := 1; i <= 5; i++ {
		if err := writeStr(fmt.Sprintf("%010d 00000 n \n", offsets[i])); err != nil {
			return err
		}
	}

	// trailer
	trailer := fmt.Sprintf(
		"trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n",
		xrefOffset,
	)

	return writeStr(trailer)
}