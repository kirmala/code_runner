package language

import (
	"fmt"

	"github.com/kirmala/code_runner/consumer/internal/domain"
)

type launcher interface {
	script(code string) string
}

type interpreted struct {
	file        string
	interpreter string
}

func (l interpreted) script(code string) string {
	return fmt.Sprintf("echo '%s' > %s && %s %s", code, l.file, l.interpreter, l.file)
}

type compiled struct {
	file     string
	compiler string
}

func (l compiled) script(code string) string {
	return fmt.Sprintf("echo '%s' > %s && %s %s -o /tmp/code && /tmp/code", code, l.file, l.compiler, l.file)
}

type Language struct {
	Image    string
	launcher launcher
}

func (l Language) Command(code string) []string {
	return []string{"sh", "-c", l.launcher.script(code)}
}

var languages = map[domain.Translator]Language{
	domain.PythonTranslator: {
		Image:    "python:3.11-slim",
		launcher: interpreted{file: "/tmp/code.py", interpreter: "python3"},
	},
	domain.GppTranslator: {
		Image:    "gcc:13",
		launcher: compiled{file: "/tmp/code.cpp", compiler: "g++"},
	},
	domain.ClangTranslator: {
		Image:    "silkeh/clang:16",
		launcher: compiled{file: "/tmp/code.cpp", compiler: "clang"},
	},
}

func Find(translator domain.Translator) (Language, bool) {
	lang, ok := languages[translator]
	return lang, ok
}
