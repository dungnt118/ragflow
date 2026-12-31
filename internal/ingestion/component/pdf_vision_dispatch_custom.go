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
	"math"
	"sort"
	"strings"
	"unicode"

	"gorm.io/gorm"
	"ragflow/internal/dao"
	modelModule "ragflow/internal/entity/models"
	"ragflow/internal/ingestion/component/schema"
	"ragflow/internal/parser/parser"
	"ragflow/internal/utility"
)

const defaultAutoOCREmptyScanMinChars = 10

// maybeFallbackEmptyScanPDF detects PDF pages whose primary parse yielded
// little or no extracted text when pdf.auto_ocr_on_empty_scan is enabled and
// re-runs only those empty pages through the configured OCR or Vision model.
func maybeFallbackEmptyScanPDF(
	ctx context.Context,
	db *gorm.DB,
	filename string,
	binary []byte,
	inputs map[string]any,
	setups map[string]schema.ParserSetup,
	vision visionSettings,
	dispatched parser.ParseResult,
) (parser.ParseResult, bool, error) {
	if len(binary) == 0 {
		return dispatched, false, nil
	}
	pdfSetup, ok := setups["pdf"]
	if !ok {
		return dispatched, false, nil
	}
	enabled, _ := pdfSetup["auto_ocr_on_empty_scan"].(bool)
	if !enabled {
		return dispatched, false, nil
	}

	minChars := defaultAutoOCREmptyScanMinChars
	if rawMin, exists := pdfSetup["auto_ocr_min_chars"]; exists && rawMin != nil {
		if n, ok := schema.NumericFromAny(rawMin); ok && int(n) > 0 {
			minChars = int(n)
		}
	}

	configuredPages, err := utility.NormalizePDFPages(pdfSetup["pages"])
	if err != nil {
		return parser.ParseResult{}, false, fmt.Errorf("parser: auto_ocr_on_empty_scan pages: %w", err)
	}

	pageCount := int(parserPageCount(dispatched.File))
	pageRunes := make(map[int]int)
	totalRunes := 0
	for _, item := range dispatched.JSON {
		runes := countPDFItemNonSpaceRunes(item)
		totalRunes += runes
		if page := extractPDFItemPageNumber(item); page > 0 {
			pageRunes[page] += runes
		}
	}

	var emptyPages []int
	var emptyPageRanges [][]int
	wholeDocFallback := false
	if pageCount > 0 {
		for p := 1; p <= pageCount; p++ {
			if !utility.PDFPageInRanges(configuredPages, p) {
				continue
			}
			if pageRunes[p] < minChars {
				emptyPages = append(emptyPages, p)
				emptyPageRanges = append(emptyPageRanges, []int{p, p})
			}
		}
		if len(emptyPages) == 0 {
			return dispatched, false, nil
		}
	} else {
		if totalRunes >= minChars {
			return dispatched, false, nil
		}
		wholeDocFallback = true
		emptyPageRanges = configuredPages
	}

	tenantID, _ := getString(inputs, "tenant_id")
	if strings.TrimSpace(tenantID) == "" {
		dispatched.Warnings = append(dispatched.Warnings, "auto_ocr_on_empty_scan skipped: tenant_id is missing")
		return dispatched, false, nil
	}

	explicitModel := strings.TrimSpace(getStringOr(pdfSetup, "auto_ocr_model_id", ""))
	fallbackModelID := explicitModel
	if fallbackModelID == "" {
		fallbackModelID = strings.TrimSpace(vision.modelID)
	}

	var fallbackRes parser.ParseResult
	var fallbackErr error
	switch {
	case fallbackModelID != "" && isMiniCPMOCRModelSelector(ctx, db, tenantID, fallbackModelID):
		fallbackRes, fallbackErr = dispatchMiniCPMOCRPDF(ctx, db, filename, binary, tenantID, fallbackModelID)
	case fallbackModelID != "" && isNaceOCRModelSelector(ctx, db, tenantID, fallbackModelID):
		fallbackRes, fallbackErr = dispatchNaceOCRPDF(ctx, db, filename, binary, tenantID, fallbackModelID, emptyPageRanges)
	case fallbackModelID != "" && isMistralOCRModelSelector(ctx, db, tenantID, fallbackModelID):
		fallbackRes, fallbackErr = dispatchOCRModelPDF(ctx, db, filename, binary, tenantID, fallbackModelID,
			"Mistral OCR", "mistral", &modelModule.OCRConfig{Pages: emptyPageRanges})
	default:
		fallbackRes, fallbackErr = dispatchPDFVision(ctx, db, filename, binary, tenantID, fallbackModelID, emptyPageRanges)
	}

	if fallbackErr != nil {
		if ctx.Err() == nil && explicitModel == "" && isMissingFallbackModelError(db, fallbackErr) {
			dispatched.Warnings = append(dispatched.Warnings, "auto_ocr_on_empty_scan: no OCR/Vision model configured: "+fallbackErr.Error())
			return dispatched, false, nil
		}
		return parser.ParseResult{}, false, fallbackErr
	}

	recoveredSet := make(map[int]struct{}, len(emptyPages))
	for _, p := range emptyPages {
		recoveredSet[p] = struct{}{}
	}
	recoveredPages := append([]int(nil), emptyPages...)
	if wholeDocFallback {
		seenRecovered := make(map[int]struct{})
		for _, item := range fallbackRes.JSON {
			if p := extractPDFItemPageNumber(item); p > 0 {
				if _, ok := seenRecovered[p]; !ok {
					seenRecovered[p] = struct{}{}
					recoveredPages = append(recoveredPages, p)
				}
				recoveredSet[p] = struct{}{}
			}
		}
		sort.Ints(recoveredPages)
	}

	merged := make([]parser.DocItem, 0, len(dispatched.JSON)+len(fallbackRes.JSON))
	for _, item := range dispatched.JSON {
		p := extractPDFItemPageNumber(item)
		if _, recovered := recoveredSet[p]; recovered && isEmptyPDFTextItem(item) {
			continue
		}
		merged = append(merged, item)
	}
	merged = append(merged, fallbackRes.JSON...)
	sort.SliceStable(merged, func(i, j int) bool {
		pi := extractPDFItemPageNumber(merged[i])
		pj := extractPDFItemPageNumber(merged[j])
		if pi == 0 {
			pi = math.MaxInt
		}
		if pj == 0 {
			pj = math.MaxInt
		}
		return pi < pj
	})

	dispatched.JSON = merged
	if dispatched.File == nil {
		dispatched.File = map[string]any{"name": filename}
	}
	dispatched.File["auto_ocr_fallback_triggered"] = true
	dispatched.File["auto_ocr_fallback_pages"] = recoveredPages
	if parserPageCount(dispatched.File) == 0 {
		if fallbackPages := parserPageCount(fallbackRes.File); fallbackPages > 0 {
			dispatched.File["page_count"] = int(fallbackPages)
		}
	}
	if len(fallbackRes.Warnings) > 0 {
		dispatched.Warnings = append(dispatched.Warnings, fallbackRes.Warnings...)
	}
	return dispatched, true, nil
}

func isMissingFallbackModelError(db *gorm.DB, err error) bool {
	if err == nil {
		return false
	}
	if db == nil || dao.IsNotFoundErr(err) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "no default ") ||
		strings.Contains(msg, "load default model settings") ||
		strings.Contains(msg, "no usable vision model") ||
		strings.Contains(msg, "db is nil")
}

func countNonSpaceRunes(s string) int {
	count := 0
	for _, r := range s {
		if !unicode.IsSpace(r) {
			count++
		}
	}
	return count
}

func countPDFItemNonSpaceRunes(item parser.DocItem) int {
	if item == nil {
		return 0
	}
	if ti, ok := item.(parser.TableItem); ok && ti.Table != nil {
		total := countNonSpaceRunes(ti.Table.Caption)
		for _, row := range ti.Table.Grid {
			for _, cell := range row {
				if !cell.Covered {
					total += countNonSpaceRunes(cell.Text)
				}
			}
		}
		return total
	}
	m := item.ToMap()
	if txt, ok := m["text"].(string); ok {
		return countNonSpaceRunes(txt)
	}
	return 0
}

func isEmptyPDFTextItem(item parser.DocItem) bool {
	if item == nil {
		return true
	}
	m := item.ToMap()
	docType, _ := m[parser.DocTypeKey].(string)
	if docType != "" && docType != parser.DocTypeText {
		return false
	}
	txt, _ := m["text"].(string)
	return countNonSpaceRunes(txt) == 0
}

func extractPDFItemPageNumber(item parser.DocItem) int {
	if item == nil {
		return 0
	}
	m := item.ToMap()
	if n, ok := schema.NumericFromAny(m["page_number"]); ok && int(n) > 0 {
		return int(n)
	}
	for _, key := range []string{"positions", "_pdf_positions"} {
		switch pos := m[key].(type) {
		case [][]any:
			if len(pos) > 0 && len(pos[0]) > 0 {
				if n, ok := schema.NumericFromAny(pos[0][0]); ok && int(n) > 0 {
					return int(n)
				}
			}
		case [][]float64:
			if len(pos) > 0 && len(pos[0]) > 0 && int(pos[0][0]) > 0 {
				return int(pos[0][0])
			}
		case []any:
			if len(pos) > 0 {
				if row, ok := pos[0].([]any); ok && len(row) > 0 {
					if n, ok := schema.NumericFromAny(row[0]); ok && int(n) > 0 {
						return int(n)
					}
				} else if n, ok := schema.NumericFromAny(pos[0]); ok && int(n) > 0 {
					return int(n)
				}
			}
		}
	}
	return 0
}
