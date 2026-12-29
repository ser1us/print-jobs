package lang_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"app/lang"
)

var used = regexp.MustCompile(`lang\.Get\(\w+, ("(?:[^"\\]|\\.)*")`)

func TestEveryTextHasAGermanTranslation(t *testing.T) {
	content, err := lang.Files.ReadFile("de.json")
	if err != nil {
		t.Fatal(err)
	}
	var german map[string]any
	if err := json.Unmarshal(content, &german); err != nil {
		t.Fatal(err)
	}
	for text, translation := range german {
		if translation == "" {
			t.Errorf("%q has no translation", text)
		}
	}

	found := 0
	err = filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (entry.Name() == "node_modules" || entry.Name() == "storage") {
			return filepath.SkipDir
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, match := range used.FindAllSubmatch(source, -1) {
			text, err := strconv.Unquote(string(match[1]))
			if err != nil {
				return err
			}
			found++
			if german[text] == nil {
				t.Errorf("%s: %q has no translation", path, text)
			}
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found == 0 {
		t.Error("found no texts to check")
	}
}
