package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/lighttiger2505/liary/internal"
	"github.com/urfave/cli"
)

func TestEditShow(t *testing.T) {
	dir := t.TempDir()
	month := filepath.Join(dir, "2018", "02")
	if err := os.MkdirAll(month, 0700); err != nil {
		t.Fatal(err)
	}
	const content = "# Diary\n日記"
	if err := os.WriteFile(filepath.Join(month, "05-field_notes.md"), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	cfg := &internal.Config{DiaryDir: dir, Editor: "unexpected-editor"}
	command := EditCommand
	command.Action = func(c *cli.Context) error { return editDiary(c, cfg) }
	run := func(args ...string) (string, error) {
		var output bytes.Buffer
		app := cli.NewApp()
		app.Commands = []cli.Command{command}
		app.Writer = &output
		err := app.Run(append([]string{"liary", "edit"}, args...))
		return output.String(), err
	}

	t.Run("date and suffix", func(t *testing.T) {
		got, err := run("--show", "--date", "2018-02-05", "field notes")
		if err != nil || got != content {
			t.Fatalf("got %q, %v; want %q, nil", got, err, content)
		}
	})

	t.Run("relative file", func(t *testing.T) {
		got, err := run("-s", "-f", "2018/02/05-field_notes.md")
		if err != nil || got != content {
			t.Fatalf("got %q, %v; want %q, nil", got, err, content)
		}
	})

	t.Run("missing diary", func(t *testing.T) {
		got, err := run("--show", "--date", "2019-01-01")
		if !os.IsNotExist(err) || got != "" {
			t.Fatalf("got %q, %v; want a missing file error and no output", got, err)
		}
		if _, err := os.Stat(filepath.Join(dir, "2019")); !os.IsNotExist(err) {
			t.Fatalf("unexpected diary directory, stat error: %v", err)
		}
	})

	t.Run("conflicting options", func(t *testing.T) {
		got, err := run("--show", "--path", "--date", "2018-02-05", "field notes")
		if err == nil || got != "" {
			t.Fatalf("got %q, %v; want an error and no output", got, err)
		}
	})
}
