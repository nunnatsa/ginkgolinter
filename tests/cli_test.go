package tests_test

import (
	"flag"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"

	"github.com/nunnatsa/ginkgolinter/cmd/ginkgolinter/cli"
)

var testsFlag = flag.String("tests", "", `a comma separated list of txtar files names (under tests/testdata), without the path and the extension. If set, run only these tests; e.g. --files=len,focus"`)

func TestMain(m *testing.M) {
	pwd, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	if err = os.Setenv("HOME", path.Join(pwd, "cli-test")); err != nil {
		panic(err)
	}

	testscript.Main(m, map[string]func(){
		"ginkgolinter": cli.Main,
	})
}

func TestCli(t *testing.T) {
	if os.Getenv("RUN_CLI_TESTS") != "true" {
		t.Skipf(`Skipping CLI tests. These tests are not unit tests, but more like integration tests.
The tests will run when the RUN_CLI_TESTS environment variable is set to "true"`)
	}

	pwd, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	if !strings.HasSuffix(pwd, "tests") {
		pwd = path.Join(pwd, "tests")
	}

	dir := path.Join(pwd, "testdata")
	var files []string
	for file := range strings.SplitSeq(*testsFlag, ",") {
		if file = strings.TrimSpace(file); file != "" {
			files = append(files, path.Join(dir, file+".txtar"))
		}
	}

	params := testscript.Params{}
	if len(files) > 0 {
		params.Files = files
	} else {
		params.Dir = dir
	}

	testscript.Run(t, params)
}
