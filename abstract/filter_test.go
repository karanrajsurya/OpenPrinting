// MFP - Miulti-Function Printers and scanners toolkit
// Abstract definition for printer and scanner interfaces
//
// Copyright (C) 2024 and up by Alexander Pevzner (pzz@apevzner.com)
// See LICENSE for license terms and conditions
//
// Filter tests

package abstract

import (
	"io"
	"testing"

	"github.com/OpenPrinting/go-mfp/imgconv"
	"github.com/OpenPrinting/go-mfp/internal/testutils"
)

// TestFilterPDFOutput tests that Filter encodes output as PDF when
// OutputFormat is set to imgconv.MIMETypePDF.
func TestFilterPDFOutput(t *testing.T) {
	doc := NewVirtualDocument(
		Resolution{200, 200},
		testutils.Images.PNG100x75rgb8,
	)

	filter := NewFilter(doc, FilterOptions{
		OutputFormat: imgconv.MIMETypePDF,
	})
	defer filter.Close()

	file, err := filter.Next()
	if err != nil {
		t.Fatalf("Next() failed: %v", err)
	}

	if got := file.Format(); got != imgconv.MIMETypePDF {
		t.Errorf("file.Format() = %q, want %q", got, imgconv.MIMETypePDF)
	}

	data, err := io.ReadAll(file)
	if err != nil {
		t.Fatalf("io.ReadAll() failed: %v", err)
	}

	if got := imgconv.MIMETypeDetect(data); got != imgconv.MIMETypePDF {
		t.Errorf("MIMETypeDetect() = %q, want %q", got, imgconv.MIMETypePDF)
	}
}
