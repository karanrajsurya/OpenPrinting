// MFP - Miulti-Function Printers and scanners toolkit
// Abstract definition for printer and scanner interfaces
//
// Copyright (C) 2024 and up by Alexander Pevzner (pzz@apevzner.com)
// See LICENSE for license terms and conditions
//
// PDF encoder tests

package imgconv

import (
	"bytes"
	"image/color"
	"strings"
	"testing"
)

func TestPDFWriter(t *testing.T) {
	tests := []struct {
		name  string
		wid   int
		hei   int
		model color.Model
		cs    string
	}{
		{
			name:  "Gray8",
			wid:   4,
			hei:   3,
			model: color.GrayModel,
			cs:    "/DeviceGray",
		},
		{
			name:  "RGBA32",
			wid:   4,
			hei:   3,
			model: color.RGBAModel,
			cs:    "/DeviceRGB",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			enc, err := NewPDFWriter(&buf, tc.wid, tc.hei, tc.model)
			if err != nil {
				t.Fatalf("NewPDFWriter() failed: %v", err)
			}

			if got := enc.MIMEType(); got != MIMETypePDF {
				t.Errorf("MIMEType() = %q, want %q", got, MIMETypePDF)
			}
			if got := enc.ColorModel(); got != tc.model {
				t.Errorf("ColorModel() = %v, want %v", got, tc.model)
			}
			if w, h := enc.Size(); w != tc.wid || h != tc.hei {
				t.Errorf("Size() = (%d, %d), want (%d, %d)", w, h, tc.wid, tc.hei)
			}

			for y := 0; y < tc.hei; y++ {
				row := NewRow(tc.model, tc.wid)
				row.Fill(color.RGBA{R: 100, G: 150, B: 200, A: 255})
				if err := enc.Write(row); err != nil {
					t.Fatalf("Write(row %d) failed: %v", y, err)
				}
			}

			if err := enc.Close(); err != nil {
				t.Fatalf("Close() failed: %v", err)
			}

			// Calling Close a second time should be safe.
			if err := enc.Close(); err != nil {
				t.Fatalf("second Close() failed: %v", err)
			}

			data := buf.Bytes()
			if mime := MIMETypeDetect(data); mime != MIMETypePDF {
				t.Errorf("MIMETypeDetect() = %q, want %q", mime, MIMETypePDF)
			}

			out := string(data)
			if !strings.HasPrefix(out, "%PDF-1.4\n") {
				t.Errorf("missing PDF header")
			}
			if !strings.HasSuffix(out, "%%EOF\n") {
				t.Errorf("missing PDF EOF marker")
			}

			for _, want := range []string{
				"1 0 obj",
				"2 0 obj",
				"3 0 obj",
				"4 0 obj",
				"5 0 obj",
				tc.cs,
				"xref",
				"trailer",
				"startxref",
			} {
				if !strings.Contains(out, want) {
					t.Errorf("PDF output missing %q", want)
				}
			}
		})
	}
}

func TestPDFWriterErrors(t *testing.T) {
	var buf bytes.Buffer

	// Invalid dimensions
	if _, err := NewPDFWriter(&buf, 0, 10, color.RGBAModel); err == nil {
		t.Errorf("expected error for zero width")
	}
	if _, err := NewPDFWriter(&buf, 10, -1, color.RGBAModel); err == nil {
		t.Errorf("expected error for negative height")
	}

	enc, err := NewPDFWriter(&buf, 2, 1, color.GrayModel)
	if err != nil {
		t.Fatalf("NewPDFWriter() failed: %v", err)
	}

	// Row narrower than image width
	if err := enc.Write(NewRow(color.GrayModel, 1)); err == nil {
		t.Errorf("expected error for short row")
	}

	// Valid row
	if err := enc.Write(NewRow(color.GrayModel, 2)); err != nil {
		t.Fatalf("Write() failed: %v", err)
	}

	// Too many rows
	if err := enc.Write(NewRow(color.GrayModel, 2)); err == nil {
		t.Errorf("expected error for extra row")
	}

	// Close and then attempt to write
	if err := enc.Close(); err != nil {
		t.Fatalf("Close() failed: %v", err)
	}
	if err := enc.Write(NewRow(color.GrayModel, 2)); err == nil {
		t.Errorf("expected error writing to closed writer")
	}
}