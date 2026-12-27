// Package spec holds the frozen Nacos 3.x Admin API contract: the generated
// operation metadata table plus lookup and coverage helpers.
package spec

import (
	"fmt"
	"strings"
)

// Param describes one request parameter of an operation.
type Param struct {
	Name        string
	In          string // query, form, path, header, ...
	Type        string // string, integer, number, boolean, array, object, file
	Required    bool
	Default     string
	Description string
	Enum        []string
}

// Operation describes one /v3/admin/* endpoint from the Swagger snapshot.
type Operation struct {
	Chapter      string
	Method       string
	Path         string
	Summary      string
	Description  string
	OperationID  string
	Since        string
	Deprecated   bool
	Security     bool
	HasJSONBody  bool
	HasMultipart bool
	HasBinary    bool
	Paged        bool
	Cursor       bool
	PathParam    bool
	Tags         []string
	Params       []Param
}

var (
	byChapter    map[string]*Operation
	byMethodPath map[string]*Operation
)

func init() {
	byChapter = make(map[string]*Operation, len(operations))
	byMethodPath = make(map[string]*Operation, len(operations))
	for i := range operations {
		op := &operations[i]
		byChapter[op.Chapter] = op
		byMethodPath[op.Method+" "+op.Path] = op
	}
}

// Operations returns all operations in documentation order.
func Operations() []Operation { return operations }

// ByChapter looks up an operation by its documentation chapter (e.g. "3.1").
func ByChapter(chapter string) *Operation { return byChapter[chapter] }

// ByMethodPath looks up an operation by HTTP method and /v3/admin path.
func ByMethodPath(method, path string) *Operation {
	return byMethodPath[strings.ToUpper(method)+" "+path]
}

// Param returns the named parameter, or nil.
func (o *Operation) Param(name string) *Param {
	if o == nil {
		return nil
	}
	for i := range o.Params {
		if o.Params[i].Name == name {
			return &o.Params[i]
		}
	}
	return nil
}

// HasParam reports whether the operation declares a parameter with the name.
func (o *Operation) HasParam(name string) bool { return o.Param(name) != nil }

// ExpectedCounts pins the snapshot size so a silently truncated table fails.
var ExpectedCounts = map[string]int{
	"GET":    76,
	"POST":   59,
	"PUT":    40,
	"DELETE": 20,
}

// ExpectedTotal is the number of unique endpoints in the Nacos 3.3.0-RC snapshot.
const ExpectedTotal = 195

// CheckCoverage validates the generated table against the frozen expectations.
func CheckCoverage() error {
	if len(operations) != ExpectedTotal {
		return fmt.Errorf("spec table has %d operations, want %d", len(operations), ExpectedTotal)
	}
	counts := map[string]int{}
	seen := map[string]bool{}
	for _, op := range operations {
		key := op.Method + " " + op.Path
		if seen[key] {
			return fmt.Errorf("duplicate operation %s", key)
		}
		seen[key] = true
		if op.Chapter == "" {
			return fmt.Errorf("operation %s has no chapter", key)
		}
		if !strings.HasPrefix(op.Path, "/v3/admin/") {
			return fmt.Errorf("operation %s is outside /v3/admin/*", key)
		}
		counts[op.Method]++
	}
	for method, want := range ExpectedCounts {
		if counts[method] != want {
			return fmt.Errorf("method %s: got %d operations, want %d", method, counts[method], want)
		}
	}
	return nil
}
