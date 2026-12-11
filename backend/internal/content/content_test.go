package content

import (
	"testing"

	"github.com/diverwil1995/playmi/internal/game/quackcluck"
	"github.com/diverwil1995/playmi/internal/game/quiz"
)

// The embedded pool must load, so a broken content file fails CI instead of the server at startup.
func TestQuizLoads(t *testing.T) {
	pool, err := quiz.LoadQuestions(Quiz)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d quiz questions", len(pool))
}

func TestQuackCluckLoads(t *testing.T) {
	pool, err := quackcluck.LoadPrompts(QuackCluck)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d Quack & Cluck prompts", len(pool))
}
