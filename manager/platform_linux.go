// Linux is used for the isolated integration tests. No Windows/game emulation.
package main

import (
	"fmt"
	"os"
)

func running() bool                    { return false }
func systemLanguage() locale           { return chinese }
func selectExe(locale) (string, error) { return "", fmt.Errorf("请在 Windows 使用目录选择器") }
func launch(target string) error       { fmt.Println(target); return nil }
func alert(msg string)                 { fmt.Fprintln(os.Stderr, msg) }
