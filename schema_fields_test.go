package graphann

import (
	"bufio"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// schemaProperties returns the top-level property names of one spec schema.
// It relies on the spec layout: schemas at four-space indent, "properties:" at
// six, property names at eight.
func schemaProperties(t *testing.T, schema string) map[string]bool {
	t.Helper()
	spec := filepath.Join("api", "openapi", "spec.yaml")
	if _, err := os.Stat(spec); os.IsNotExist(err) {
		spec = filepath.Join("..", "api", "openapi", "spec.yaml")
	}
	f, err := os.Open(spec)
	if err != nil {
		t.Fatalf("open vendored spec: %v", err)
	}
	defer f.Close()

	schemaRe := regexp.MustCompile(`^    ([A-Za-z0-9_]+):\s*$`)
	propRe := regexp.MustCompile(`^        ([A-Za-z0-9_]+):\s*$`)
	props := map[string]bool{}
	inSchemas, inSchema, inProps := false, false, false
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "  schemas:") {
			inSchemas = true
			continue
		}
		if !inSchemas {
			continue
		}
		if m := schemaRe.FindStringSubmatch(line); m != nil {
			inSchema, inProps = m[1] == schema, false
			continue
		}
		if !inSchema {
			continue
		}
		if strings.HasPrefix(line, "      properties:") {
			inProps = true
			continue
		}
		if inProps && strings.HasPrefix(line, "      ") && !strings.HasPrefix(line, "       ") {
			inProps = false
		}
		if m := propRe.FindStringSubmatch(line); m != nil && inProps {
			props[m[1]] = true
		}
	}
	if len(props) == 0 {
		t.Fatalf("schema %s: no properties found in the vendored spec", schema)
	}
	return props
}

func jsonFields(typ reflect.Type) map[string]bool {
	fields := map[string]bool{}
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if f.Anonymous {
			for name := range jsonFields(f.Type) {
				fields[name] = true
			}
			continue
		}
		if name, _, _ := strings.Cut(f.Tag.Get("json"), ","); name != "" && name != "-" {
			fields[name] = true
		}
	}
	return fields
}

// knownSchemaGaps lists spec properties left out on purpose, with the reason.
var knownSchemaGaps = map[string]map[string]string{}

// TestEverySpecPropertyHasAField fails when a response schema gains a
// property that the hand-written type does not carry. TestSpecCoversAllOperations
// checks operations only, so a dropped field would otherwise pass CI.
func TestEverySpecPropertyHasAField(t *testing.T) {
	mirrored := map[string]reflect.Type{
		"IndexInfo":          reflect.TypeOf(Index{}),
		"Job":                reflect.TypeOf(Job{}),
		"JobListResponse":    reflect.TypeOf(ListJobsResponse{}),
		"ClusterIndexCounts": reflect.TypeOf(ClusterIndexCounts{}),
		"ClusterJobs":        reflect.TypeOf(ClusterJobsResponse{}),

		"ListDocumentsResponse": reflect.TypeOf(ListDocumentsResponse{}),
		"ListShardStatus":       reflect.TypeOf(ListShardStatus{}),
	}
	for schema, typ := range mirrored {
		t.Run(schema, func(t *testing.T) {
			have := jsonFields(typ)
			var missing []string
			for name := range schemaProperties(t, schema) {
				if !have[name] && knownSchemaGaps[schema][name] == "" {
					missing = append(missing, name)
				}
			}
			sort.Strings(missing)
			if len(missing) > 0 {
				t.Errorf("%s has no field for %s properties %v: add the field, or list it in knownSchemaGaps with a reason", typ.Name(), schema, missing)
			}
		})
	}
}
