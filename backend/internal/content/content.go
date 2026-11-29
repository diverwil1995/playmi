package content

import _ "embed"

// Quiz is the built-in quiz question pool in Traditional Chinese, in the format quiz.LoadQuestions reads.
// The correct option is listed first here for easy review; each match shuffles the options.
//
//go:embed quiz.zh-TW.json
var Quiz []byte

// FlagNames maps each drawable flag's code to its Traditional Chinese name, in the format flagmemory.LoadFlags
// reads. The images are in frontend/public/flags.
//
//go:embed flags.zh-TW.json
var FlagNames []byte

// FlagRules lists the flags never drawn, each with the reason, and the groups of nearly identical flags.
//
//go:embed flags.json
var FlagRules []byte
