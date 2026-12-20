package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/lighttiger2505/liary/internal"
	"github.com/urfave/cli"
)

var AppendCommand = cli.Command{
	Name:    "append",
	Aliases: []string{"a"},
	Usage:   "grep diary",
	Action:  AppendAction,
	Flags: []cli.Flag{
		cli.BoolFlag{
			Name:  "code, c",
			Usage: "append code block",
		},
		cli.StringFlag{
			Name:  "language, g",
			Usage: "code block language",
		},
		cli.IntFlag{
			Name:  "before-append, B",
			Usage: "NUM of blank line to add before content to be append",
			Value: 1,
		},
		cli.IntFlag{
			Name:  "after-append, A",
			Usage: "NUM of blank line to add after content to be append",
			Value: 1,
		},
	},
}

func AppendAction(c *cli.Context) error {
	cfg, err := internal.GetConfig()
	if err != nil {
		return err
	}

	// Getting time for target diary
	date := c.String("date")
	before := c.Int("before")
	after := c.Int("after")
	targetTime, err := internal.GetTargetTime(date, before, after)
	if err != nil {
		return err
	}

	workspace := cfg.DiaryDir
	workspaceFlag := c.GlobalString("workspace")
	if workspaceFlag != "" {
		w, err := cfg.GetWorkSpace(workspaceFlag)
		if err != nil {
			return err
		}
		workspace = w
	}

	// Getting diary path
	suffix := suffixJoin(c.String("suffix"))
	targetPath, err := internal.DiaryPath(targetTime, workspace, suffix)
	if err != nil {
		return err
	}

	// Make directory
	targetDirPath := filepath.Dir(targetPath)
	if err := internal.MakeDir(targetDirPath); err != nil {
		return err
	}

	appendVal, err := internal.GetAppendValue(c.Args())
	if err != nil {
		return fmt.Errorf("failed get append value %s", err)
	}

	code := c.Bool("code")
	lang := c.String("language")
	numLineBefore := c.Int("before-append")
	numLineAfter := c.Int("after-append")
	if appendVal != "" {
		if code {
			return appendCodeBlock(targetPath, appendVal, numLineBefore, numLineAfter, lang)
		}
		return appendText(targetPath, appendVal, numLineBefore, numLineAfter)
	}
	return nil
}

func appendText(path string, val string, numLineBefore, numLineAfter int) error {
	content := blankLines(numLineBefore) + val + "\n" + blankLines(numLineAfter)
	return appendToFile(path, content)
}
func appendCodeBlock(path string, val string, numLineBefore, numLineAfter int, lang string) error {
	content := blankLines(numLineBefore) + "```" + lang + "\n" + val + "\n```" + blankLines(numLineAfter)
	return appendToFile(path, content)
}

func appendToFile(path string, content string) error {
	// Make diary file
	err := internal.MakeFile(path)
	if err != nil {
		return err
	}

	// Open diary file
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed append diary. %s", err.Error())
	}

	// Append content
	if _, err := file.WriteString(content); err != nil {
		_ = file.Close()
		return fmt.Errorf("failed append diary. %s", err.Error())
	}
	return file.Close()
}

func blankLines(num int) string {
	return strings.Repeat("\n", num)
}
