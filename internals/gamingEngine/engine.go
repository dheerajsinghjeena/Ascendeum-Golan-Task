package gamingengine

import (
	"fmt"
	"go-lang-task/internals/models"
	"sync"
	"time"
)

type GameEngine struct {
	mu        sync.Mutex
	winner    *models.UserRequestStruct
	finished  bool
	StartTime time.Time
	Correct   int
	Incorrect int
}

func (g *GameEngine) ProcessUser(user models.UserRequestStruct) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// If winner already exists, ignore
	// set start time on first request
	if g.StartTime.IsZero() {
		g.StartTime = time.Now()
	}

	if user.AnswerFlag {
		g.Correct++
	} else {
		g.Incorrect++
	}

	if g.finished {
		return
	}

	// Check if this user has correct answer
	if user.AnswerFlag {
		g.winner = &user
		g.finished = true

		elapsedTime := time.Since(g.StartTime)
		fmt.Printf("Winner found! UserId: %d and total time to find the winner is %v\n", user.UserId, elapsedTime)
	}
}
