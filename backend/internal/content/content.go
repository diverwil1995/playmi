package content

import _ "embed"

// Quiz is the built-in quiz question pool in Traditional Chinese, in the format quiz.LoadQuestions reads.
// The correct option is listed first here for easy review; each match shuffles the options.
//
//go:embed quiz.zh-TW.json
var Quiz []byte

// QuackCluck is the built-in Quack & Cluck prompt pool in Traditional Chinese, in the format
// quackcluck.LoadPrompts reads.
//
//go:embed quackcluck.zh-TW.json
var QuackCluck []byte

//go:embed flags.zh-TW.json
var flagNamesZh []byte

//go:embed flags.en.json
var flagNamesEn []byte

// FlagNames maps each language to its names file, which maps each drawable flag's code to its name, in the
// format flagmemory.LoadFlags reads. The images are in frontend/public/flags.
var FlagNames = map[string][]byte{"zh-TW": flagNamesZh, "en": flagNamesEn}

// FlagRules lists the flags never drawn, each with the reason, and the groups of nearly identical flags.
//
//go:embed flags.json
var FlagRules []byte
