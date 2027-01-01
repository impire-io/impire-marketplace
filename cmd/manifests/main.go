// Command manifests runs the manifest check of the library this repository
// pins over every manifest marketplace.json lists, and fails naming the
// solution, its manifest and the field the check refuses
// (02-DESIGN/solutions/the-solutions-service.md § marketplaces). It is the
// job `manifests` of .github/workflows/check.yml; the check of
// marketplace.json itself is the job `marketplace` there.
//
// The solutions service decides: it checks every manifest again when it
// reads this repository, against the install it runs in, and lists a
// solution that fails *not available*. This check refuses before a pull
// request merges what the service would refuse for its grammar.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/impire-io/impire-sdk-go/solution"
)

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	os.Exit(run(root, os.Stdout, os.Stderr))
}

// run checks the marketplace at root and answers the exit code: 0 when every
// manifest passes, 1 when one does not or the list cannot be read.
func run(root string, stdout, stderr io.Writer) int {
	refusals, n, err := check(root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	for _, r := range refusals {
		fmt.Fprintln(stderr, r)
	}
	if len(refusals) > 0 {
		return 1
	}
	fmt.Fprintf(stdout, "manifests ok: %d checked\n", n)
	return 0
}

// listing is what this check reads of marketplace.json: the solutions, each a
// name and the path of its manifest from the repository's root.
type listing struct {
	Solutions []struct {
		Name string `json:"name"`
		Path string `json:"path"`
	} `json:"solutions"`
}

// check reads root/marketplace.json and checks every manifest it lists,
// answering one refusal per manifest that fails, each naming the solution,
// the manifest's path and the field, and how many manifests it checked.
func check(root string) (refusals []string, checked int, err error) {
	data, err := os.ReadFile(filepath.Join(root, "marketplace.json"))
	if err != nil {
		return nil, 0, err
	}
	var l listing
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, 0, fmt.Errorf("marketplace.json: %w", err)
	}
	for _, s := range l.Solutions {
		if err := checkManifest(filepath.Join(root, s.Path)); err != nil {
			refusals = append(refusals, fmt.Sprintf("solution %s: %s: %v", s.Name, s.Path, err))
		}
		checked++
	}
	return refusals, checked, nil
}

// checkManifest is the library's check of one manifest, the one it carries for
// whoever writes a manifest (solution.Advise): its strict read, which refuses
// a manifest of another grammar naming `grammar` and a key the grammar does
// not hold naming the key, and then the grammar's checks, each refusal naming
// the field. What only the platform decides — its own names, the ceiling, a
// view's processing — it does not look at.
func checkManifest(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	// Refusal is a pointer to a type: returned as it is, a nil one would be
	// an error that is not nil.
	if advice := solution.Advise(data); advice.Refusal != nil {
		return advice.Refusal
	}
	return nil
}
