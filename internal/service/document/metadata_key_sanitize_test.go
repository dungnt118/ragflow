//
// Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package document

import (
	"context"
	"reflect"
	"testing"

	"ragflow/internal/dao"
	"ragflow/internal/service"
)

type recordingMetadataEngine struct {
	fakeChatDocEngine
	docID    string
	kbID     string
	tenantID string
	meta     map[string]any
	calls    int
}

func (e *recordingMetadataEngine) UpdateMetadata(_ context.Context, docID, kbID string, meta map[string]interface{}, tenantID string) error {
	e.calls++
	e.docID = docID
	e.kbID = kbID
	e.tenantID = tenantID
	e.meta = meta
	return nil
}

func TestSanitizeDocumentMetadataKey(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"slug.vi", "slug_vi"},
		{"meta.count", "meta_count"},
		{"author.username", "author_username"},
		{"media[*].mediaUrl", "media_mediaUrl"},
		{"items[0].tags[*].name", "items_tags_name"},
		{"menuId", "menuId"},
		{"_id", "_id"},
		{"...", ""},
	}
	for _, tc := range tests {
		if got := sanitizeDocumentMetadataKey(tc.in); got != tc.want {
			t.Errorf("sanitizeDocumentMetadataKey(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestSanitizeDocumentMetadataKeys(t *testing.T) {
	if got := sanitizeDocumentMetadataKeys(nil); got != nil {
		t.Fatalf("nil input = %#v, want nil", got)
	}
	empty := map[string]any{}
	if got := sanitizeDocumentMetadataKeys(empty); len(got) != 0 {
		t.Fatalf("empty input = %#v, want empty", got)
	}

	nested := map[string]any{"login": "octocat"}
	flat := map[string]any{"menuId": "m1", "user": nested}
	gotFlat := sanitizeDocumentMetadataKeys(flat)
	if !reflect.DeepEqual(gotFlat["user"], nested) || gotFlat["menuId"] != "m1" {
		t.Fatalf("flat fast-path altered map: %#v", gotFlat)
	}

	// Explicit flat key takes precedence over synthesized dotted key.
	mixed := map[string]any{
		"slug_vi": "explicit-flat",
		"slug.vi": "from-dotted",
		"status":  "published",
	}
	gotMixed := sanitizeDocumentMetadataKeys(mixed)
	wantMixed := map[string]any{
		"slug_vi": "explicit-flat",
		"status":  "published",
	}
	if !reflect.DeepEqual(gotMixed, wantMixed) {
		t.Fatalf("mixed = %#v, want %#v", gotMixed, wantMixed)
	}

	// Deterministic collision resolution: "a.b" sorts before "a[0].b".
	colliding := map[string]any{
		"a.b":    "from-dot",
		"a[0].b": "from-index",
		"...":    "dropped",
	}
	gotColliding := sanitizeDocumentMetadataKeys(colliding)
	wantColliding := map[string]any{
		"a_b": "from-dot",
	}
	if !reflect.DeepEqual(gotColliding, wantColliding) {
		t.Fatalf("colliding = %#v, want %#v", gotColliding, wantColliding)
	}
}

func TestSetDocumentMetadataSanitizesDottedKeys(t *testing.T) {
	db := setupServiceTestDB(t)
	pushServiceDB(t, db)
	insertTestKB(t, "kb-1", "tenant-1", 1, 0, 0)
	insertNamedTestDoc(t, "doc-1", "kb-1", "post.md", 0, 0)

	engine := newMetadataDocEngine(map[string]map[string]interface{}{}, map[string]string{})
	svc := testDocumentService(t)
	svc.docEngine = engine
	svc.metadataSvc = service.NewMetadataServiceForTest(dao.NewKnowledgebaseDAO(), engine)

	err := svc.SetDocumentMetadata(t.Context(), "doc-1", map[string]any{
		"slug.vi": "cu-dan-dang-ky",
		"menuId":  "m1",
		"status":  "published",
	})
	if err != nil {
		t.Fatalf("SetDocumentMetadata failed: %v", err)
	}
	want := map[string]interface{}{
		"slug_vi": "cu-dan-dang-ky",
		"menuId":  "m1",
		"status":  "published",
	}
	if !reflect.DeepEqual(engine.records["doc-1"], want) {
		t.Fatalf("stored metadata = %#v, want %#v", engine.records["doc-1"], want)
	}
}

func TestSyncDocumentUpsertSanitizesDottedMetadataKeys(t *testing.T) {
	svc, _, _, input := setupSyncDocumentTest(t, false)
	engine := &recordingMetadataEngine{}
	svc.docEngine = engine
	svc.metadataSvc = service.NewMetadataServiceForTest(dao.NewKnowledgebaseDAO(), engine)
	input.SourceDocument.Metadata = map[string]any{
		"slug.vi":           "huong-dan",
		"media[*].mediaUrl": "https://cdn/1.png",
		"updatedAt":         "2026-12-30T07:00:58.696Z",
	}

	if _, err := svc.Upsert(t.Context(), input); err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}
	if engine.calls != 1 {
		t.Fatalf("UpdateMetadata calls = %d, want 1", engine.calls)
	}
	want := map[string]any{
		"slug_vi":        "huong-dan",
		"media_mediaUrl": "https://cdn/1.png",
		"updatedAt":      "2026-12-30T07:00:58.696Z",
	}
	if !reflect.DeepEqual(engine.meta, want) {
		t.Fatalf("UpdateMetadata meta = %#v, want %#v", engine.meta, want)
	}
}
