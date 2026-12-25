package docker

import (
	"fmt"

	"github.com/kirmala/code_runner/consumer/internal/domain"
)

type language interface {
	command(code string) []string
}

type interpreted struct {
	file        string
	interpreter string
}

func (l interpreted) command(code string) []string {
	script := fmt.Sprintf("echo '%s' > %s && %s %s", code, l.file, l.interpreter, l.file)
	return []string{"sh", "-c", script}
}

type compiled struct {
	file     string
	compiler string
}

func (l compiled) command(code string) []string {
	script := fmt.Sprintf("echo '%s' > %s && %s %s -o /tmp/code && /tmp/code", code, l.file, l.compiler, l.file)
	return []string{"sh", "-c", script}
}

var languages = map[domain.Translator]language{
	domain.PythonTranslator: interpreted{file: "/tmp/code.py", interpreter: "python3"},
	domain.GppTranslator:    compiled{file: "/tmp/code.cpp", compiler: "g++"},
	domain.ClangTranslator:  compiled{file: "/tmp/code.cpp", compiler: "clang"},
}
