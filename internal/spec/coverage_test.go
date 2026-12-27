package spec

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestCheckCoverage(t *testing.T) {
	if err := CheckCoverage(); err != nil {
		t.Fatal(err)
	}
}

func TestOperationFlagsMatchInventory(t *testing.T) {
	var paged, binary, jsonBody, multipart, cursor, pathParam int
	for _, op := range operations {
		if op.Paged {
			paged++
		}
		if op.HasBinary {
			binary++
		}
		if op.HasJSONBody {
			jsonBody++
		}
		if op.HasMultipart {
			multipart++
		}
		if op.Cursor {
			cursor++
		}
		if op.PathParam {
			pathParam++
		}
	}
	want := map[string][2]int{
		"paged":     {paged, 15},
		"binary":    {binary, 3},
		"jsonBody":  {jsonBody, 4},
		"multipart": {multipart, 6},
		"cursor":    {cursor, 1},
		"pathParam": {pathParam, 1},
	}
	for name, v := range want {
		if v[0] != v[1] {
			t.Errorf("%s: got %d, want %d", name, v[0], v[1])
		}
	}
}

type inventoryFile struct {
	Endpoints []struct {
		Chapter string `json:"chapter"`
		Method  string `json:"method"`
		PathV3  string `json:"pathV3"`
	} `json:"endpoints"`
}

func TestTableMatchesDocumentationInventory(t *testing.T) {
	raw, err := os.ReadFile("../../docs/research/api-inventory.json")
	if err != nil {
		t.Fatal(err)
	}
	var inv inventoryFile
	if err := json.Unmarshal(raw, &inv); err != nil {
		t.Fatal(err)
	}
	if len(inv.Endpoints) != len(operations) {
		t.Fatalf("inventory has %d endpoints, spec table has %d", len(inv.Endpoints), len(operations))
	}
	for _, e := range inv.Endpoints {
		op := ByMethodPath(e.Method, e.PathV3)
		if op == nil {
			t.Errorf("inventory endpoint %s %s missing from spec table", e.Method, e.PathV3)
			continue
		}
		if op.Chapter != e.Chapter {
			t.Errorf("%s %s chapter = %s, inventory says %s", e.Method, e.PathV3, op.Chapter, e.Chapter)
		}
	}
}

func TestSnapshotHashMatchesSourceRecord(t *testing.T) {
	raw, err := os.ReadFile("../../spec/api.json")
	if err != nil {
		t.Fatal(err)
	}
	srcRaw, err := os.ReadFile("../../spec/SOURCE.json")
	if err != nil {
		t.Fatal(err)
	}
	var src struct {
		URL     string `json:"url"`
		Version string `json:"version"`
		SHA256  string `json:"sha256"`
	}
	if err := json.Unmarshal(srcRaw, &src); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	if got := hex.EncodeToString(sum[:]); got != src.SHA256 {
		t.Errorf("spec/api.json sha256 = %s, SOURCE.json records %s", got, src.SHA256)
	}
	if src.URL == "" || src.Version == "" {
		t.Errorf("SOURCE.json missing provenance: %+v", src)
	}
	// Every swagger operation must appear in the chapter map and vice versa.
	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	count := 0
	for path, methods := range doc.Paths {
		for method := range methods {
			count++
			if op := ByMethodPath(method, path); op == nil {
				t.Errorf("swagger endpoint %s %s missing from generated table", method, path)
			}
		}
	}
	if count != ExpectedTotal {
		t.Errorf("swagger has %d operations, want %d", count, ExpectedTotal)
	}
}
