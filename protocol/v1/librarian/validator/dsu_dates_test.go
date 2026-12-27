package validator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tome-gg/librarian/protocol/v1/librarian/pkg"
)

func TestDSUCalendarDay(t *testing.T) {
	const header = `tomegg:
  type: training
  version: 0.1.0
  definition: https://protocol.tome.gg/training/0.1.0
meta:
  format:
    type: dsu
    version: 0.1.0
    definition: https://protocol.tome.gg/formats/dsu/0.1.0
content:
`
	const first = `  - id: morning
    datetime: 2023-05-01
    doing_today: testing
    done_yesterday: planning
`
	const second = `  - id: evening
    datetime: "2023-05-01T23:30:00-07:00"
    doing_today: reviewing
    done_yesterday: testing
`
	for _, tc := range []struct {
		name      string
		files     []string
		duplicate bool
	}{
		{"same file", []string{first + second}, true},
		{"different files", []string{first, second}, true},
		{"next day", []string{first + strings.Replace(second, "05-01", "05-02", 1)}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := &pkg.Directory{}
			for _, entries := range tc.files {
				path := filepath.Join(t.TempDir(), "dsu.yaml")
				if err := os.WriteFile(path, []byte(header+entries), 0600); err != nil {
					t.Fatal(err)
				}
				root.Files = append(root.Files, pkg.File{Filepath: path, Directory: root})
			}
			plan := Init(root)
			for run := 0; run < 2; run++ {
				errs := ValidatePlan(plan)
				if !tc.duplicate {
					if len(errs) != 0 {
						t.Fatalf("unexpected errors: %v", errs)
					}
					continue
				}
				if len(errs) != 1 {
					t.Fatalf("expected one duplicate, got %v", errs)
				}
				for _, want := range []string{"2023-05-01", "morning", "evening"} {
					if !strings.Contains(errs[0].Error(), want) {
						t.Errorf("expected %q in %v", want, errs[0])
					}
				}
			}
		})
	}
}
