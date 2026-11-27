package content

import _ "embed"

// Quiz is the built-in quiz question pool in Traditional Chinese, in the format quiz.LoadQuestions reads.
// The correct option is listed first here for easy review; each match shuffles the options.
//
//go:embed quiz.zh-TW.json
var Quiz []byte
