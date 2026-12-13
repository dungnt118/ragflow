//
//  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//  See the License for the specific language governing permissions and
//  limitations under the License.
//

package component

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"ragflow/internal/common"
	"ragflow/internal/entity"
	modelModule "ragflow/internal/entity/models"
	"ragflow/internal/parser/parser"

	"gorm.io/gorm"
)

type scanFallbackOCRDriver struct {
	modelModule.ModelDriver
	name      string
	gotPages  [][]int
	ocrAnswer string
}

func (d *scanFallbackOCRDriver) Name() string { return d.name }

func (d *scanFallbackOCRDriver) OCRFile(
	_ context.Context,
	_ *string,
	_ []byte,
	_ *string,
	_ *modelModule.APIConfig,
	config *modelModule.OCRConfig,
	_ *common.ModelUsage,
) (*modelModule.OCRFileResponse, error) {
	if config != nil {
		d.gotPages = config.Pages
	}
	ans := d.ocrAnswer
	return &modelModule.OCRFileResponse{
		Text: &ans,
		Pages: []modelModule.OCRPage{{
			Index:  0,
			Width:  200,
			Height: 300,
			Blocks: []modelModule.OCRBlock{{Text: ans}},
		}},
	}, nil
}

func stubScanFallbackVisionHooks(t *testing.T) {
	t.Helper()
	origPromptLoader := pdfVisionPromptLoader
	origRenderer := pdfVisionPageRenderer
	origResolver := pdfVisionModelResolver
	origInvoker := pdfVisionChatInvoker
	origResolveModelConfig := resolveModelConfig
	t.Cleanup(func() {
		pdfVisionPromptLoader = origPromptLoader
		pdfVisionPageRenderer = origRenderer
		pdfVisionModelResolver = origResolver
		pdfVisionChatInvoker = origInvoker
		resolveModelConfig = origResolveModelConfig
	})
}

func TestPDFScanOCRFallback_DisabledDoesNothing(t *testing.T) {
	stubScanFallbackVisionHooks(t)
	called := false
	pdfVisionModelResolver = func(context.Context, *gorm.DB, string, string) (modelModule.ModelDriver, string, string, *modelModule.APIConfig, error) {
		called = true
		return nil, "", "", nil, fmt.Errorf("should not be called")
	}
	setups := defaultSetups()
	dispatched := parser.ParseResult{
		File: map[string]any{"name": "scan.pdf", "page_count": 2},
		JSON: nil,
	}
	res, triggered, err := maybeFallbackEmptyScanPDF(
		t.Context(), nil, "scan.pdf", []byte("%PDF-1.4"),
		map[string]any{"tenant_id": "t1"}, setups, visionSettings{}, dispatched,
	)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if triggered || called {
		t.Fatalf("triggered=%v called=%v, want false/false", triggered, called)
	}
	if len(res.JSON) != 0 {
		t.Fatalf("len(JSON) = %d, want 0", len(res.JSON))
	}
}

func TestPDFScanOCRFallback_RecoversOnlyEmptyScanPages(t *testing.T) {
	stubScanFallbackVisionHooks(t)

	pdfVisionPromptLoader = func(string) (string, error) {
		return "Transcribe page {{ page }}.", nil
	}
	var gotRanges [][]int
	pdfVisionPageRenderer = func(_ []byte, ranges [][]int) ([]pdfVisionPage, error) {
		gotRanges = ranges
		return []pdfVisionPage{{
			PageNumber: 2,
			WidthPts:   100,
			HeightPts:  200,
			ImageURL:   "data:image/png;base64,abc",
		}}, nil
	}
	pdfVisionModelResolver = func(_ context.Context, _ *gorm.DB, tenantID, modelID string) (modelModule.ModelDriver, string, string, *modelModule.APIConfig, error) {
		if tenantID != "t1" || modelID != "" {
			return nil, "", "", nil, fmt.Errorf("unexpected tenant/model %q/%q", tenantID, modelID)
		}
		return nil, "tenant-vlm", "m1", nil, nil
	}
	pdfVisionChatInvoker = func(_ context.Context, _ modelModule.ModelDriver, _ string, _ []modelModule.Message, _ *modelModule.APIConfig) (*modelModule.ChatResponse, error) {
		ans := "SCANNED_PAGE_2_OCR_TEXT"
		return &modelModule.ChatResponse{Answer: &ans}, nil
	}

	setups := defaultSetups()
	setups["pdf"]["auto_ocr_on_empty_scan"] = true
	dispatched := parser.ParseResult{
		File: map[string]any{"name": "mixed.pdf", "page_count": 2},
		JSON: []parser.DocItem{
			parser.TextItem{Text: "Digital native page one content.", Extra: map[string]any{"page_number": 1}},
			parser.TextItem{Text: "   ", Extra: map[string]any{"page_number": 2}},
		},
	}

	res, triggered, err := maybeFallbackEmptyScanPDF(
		t.Context(), nil, "mixed.pdf", []byte("%PDF-1.4"),
		map[string]any{"tenant_id": "t1"}, setups, visionSettings{}, dispatched,
	)
	if err != nil {
		t.Fatalf("maybeFallbackEmptyScanPDF: %v", err)
	}
	if !triggered {
		t.Fatal("expected fallback to trigger")
	}
	if !reflect.DeepEqual(gotRanges, [][]int{{2, 2}}) {
		t.Fatalf("rendered ranges = %v, want [[2 2]]", gotRanges)
	}
	if got := res.File["auto_ocr_fallback_triggered"]; got != true {
		t.Fatalf("auto_ocr_fallback_triggered = %v, want true", got)
	}
	if got := res.File["auto_ocr_fallback_pages"]; !reflect.DeepEqual(got, []int{2}) {
		t.Fatalf("auto_ocr_fallback_pages = %v, want [2]", got)
	}
	if len(res.JSON) != 2 {
		t.Fatalf("len(res.JSON) = %d, want 2 (empty page-2 stub dropped)", len(res.JSON))
	}
	if got0 := res.JSON[0].ToMap()["text"]; got0 != "Digital native page one content." {
		t.Fatalf("page 1 text = %v", got0)
	}
	if got1 := res.JSON[1].ToMap()["text"]; got1 != "SCANNED_PAGE_2_OCR_TEXT" {
		t.Fatalf("page 2 text = %v", got1)
	}
}

func TestPDFScanOCRFallback_ZeroPageCountFullFallback(t *testing.T) {
	stubScanFallbackVisionHooks(t)

	pdfVisionPromptLoader = func(string) (string, error) { return "Read page {{ page }}", nil }
	pdfVisionPageRenderer = func(_ []byte, ranges [][]int) ([]pdfVisionPage, error) {
		if ranges != nil {
			t.Fatalf("ranges = %v, want nil (all pages) when page_count==0", ranges)
		}
		return []pdfVisionPage{{PageNumber: 1, WidthPts: 100, HeightPts: 100, ImageURL: "data:image/png;base64,x"}}, nil
	}
	pdfVisionModelResolver = func(context.Context, *gorm.DB, string, string) (modelModule.ModelDriver, string, string, *modelModule.APIConfig, error) {
		return nil, "tenant-vlm", "m1", nil, nil
	}
	pdfVisionChatInvoker = func(context.Context, modelModule.ModelDriver, string, []modelModule.Message, *modelModule.APIConfig) (*modelModule.ChatResponse, error) {
		ans := "RECOVERED_ZERO_PAGE_COUNT_SCAN"
		return &modelModule.ChatResponse{Answer: &ans}, nil
	}

	setups := defaultSetups()
	setups["pdf"]["auto_ocr_on_empty_scan"] = true
	res, triggered, err := maybeFallbackEmptyScanPDF(
		t.Context(), nil, "scan.pdf", []byte("%PDF-1.4"),
		map[string]any{"tenant_id": "t1"}, setups, visionSettings{},
		parser.ParseResult{File: map[string]any{"name": "scan.pdf", "page_count": 0}},
	)
	if err != nil {
		t.Fatalf("maybeFallbackEmptyScanPDF: %v", err)
	}
	if !triggered || len(res.JSON) != 1 || res.File["page_count"] != 1 {
		t.Fatalf("triggered=%v json=%d page_count=%v", triggered, len(res.JSON), res.File["page_count"])
	}
	if !strings.Contains(fmt.Sprint(res.JSON[0].ToMap()["text"]), "RECOVERED_ZERO_PAGE_COUNT_SCAN") {
		t.Fatalf("unexpected text: %#v", res.JSON[0].ToMap())
	}
}

func TestPDFScanOCRFallback_ExplicitMistralOCRSelector(t *testing.T) {
	stubScanFallbackVisionHooks(t)
	drv := &scanFallbackOCRDriver{name: "mistral", ocrAnswer: "MISTRAL_SCAN_TEXT"}
	resolveModelConfig = func(_ context.Context, _ *gorm.DB, _ string, mt entity.ModelType, ref string) (modelModule.ModelDriver, string, string, *modelModule.APIConfig, int, error) {
		if mt != entity.ModelTypeOCR || ref != "mistral-ocr-latest@default@Mistral" {
			return nil, "", "", nil, 0, fmt.Errorf("unexpected model lookup %v %q", mt, ref)
		}
		return drv, "mistral-ocr-latest", "m-ocr", &modelModule.APIConfig{}, 0, nil
	}

	setups := defaultSetups()
	setups["pdf"]["auto_ocr_on_empty_scan"] = true
	setups["pdf"]["auto_ocr_model_id"] = "mistral-ocr-latest@default@Mistral"
	res, triggered, err := maybeFallbackEmptyScanPDF(
		t.Context(), nil, "scan.pdf", []byte("%PDF-1.4"),
		map[string]any{"tenant_id": "t1"}, setups, visionSettings{},
		parser.ParseResult{File: map[string]any{"name": "scan.pdf", "page_count": 1}},
	)
	if err != nil {
		t.Fatalf("maybeFallbackEmptyScanPDF: %v", err)
	}
	if !triggered {
		t.Fatal("expected triggered == true")
	}
	if !reflect.DeepEqual(drv.gotPages, [][]int{{1, 1}}) {
		t.Fatalf("OCR pages = %v, want [[1 1]]", drv.gotPages)
	}
	if len(res.JSON) == 0 || !strings.Contains(fmt.Sprint(res.JSON[0].ToMap()["text"]), "MISTRAL_SCAN_TEXT") {
		t.Fatalf("unexpected OCR JSON: %#v", res.JSON)
	}
}

func TestPDFScanOCRFallback_CheckValidationAndGracefulNoModel(t *testing.T) {
	if _, err := NewParserComponent(map[string]any{
		"pdf": map[string]any{
			"parse_method":           "deepdoc",
			"auto_ocr_on_empty_scan": "yes",
		},
	}); err == nil {
		t.Fatal("expected Check error for non-boolean auto_ocr_on_empty_scan")
	}

	stubScanFallbackVisionHooks(t)
	pdfVisionPageRenderer = func([]byte, [][]int) ([]pdfVisionPage, error) {
		return []pdfVisionPage{{PageNumber: 1}}, nil
	}
	pdfVisionModelResolver = func(context.Context, *gorm.DB, string, string) (modelModule.ModelDriver, string, string, *modelModule.APIConfig, error) {
		return nil, "", "", nil, fmt.Errorf("no default image2text model is set")
	}
	setups := defaultSetups()
	setups["pdf"]["auto_ocr_on_empty_scan"] = true
	res, triggered, err := maybeFallbackEmptyScanPDF(
		t.Context(), nil, "scan.pdf", []byte("%PDF-1.4"),
		map[string]any{"tenant_id": "t1"}, setups, visionSettings{},
		parser.ParseResult{File: map[string]any{"name": "scan.pdf", "page_count": 1}},
	)
	if err != nil {
		t.Fatalf("expected graceful warning without error, got: %v", err)
	}
	if triggered {
		t.Fatal("expected triggered == false when no default model exists")
	}
	if len(res.Warnings) == 0 || !strings.Contains(res.Warnings[0], "auto_ocr_on_empty_scan") {
		t.Fatalf("expected warning explaining missing model, got %v", res.Warnings)
	}
}
