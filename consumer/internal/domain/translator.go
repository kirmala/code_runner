package domain

type Translator int

const (
	UnknownTranslator Translator = iota
	PythonTranslator
	ClangTranslator
	GppTranslator
)

var TranslatorName = map[Translator]string{
	UnknownTranslator: "unknown",
	PythonTranslator:  "python",
	ClangTranslator:   "clang",
	GppTranslator:     "g++",
}

func (t Translator) String() string {
	return TranslatorName[t]
}