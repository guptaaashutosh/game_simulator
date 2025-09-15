package engine

import (
	"fmt"
	"game_engine_with_user_simulation/models"
	"sync"
	"sync/atomic"
)

type GameEngine struct {
	Winner         int32
	UserID         int
	mu             sync.Mutex
	CorrectCount   int
	InCorrectCount int
	InputChannel   chan models.UserResponse
}

func NewGameEngine() *GameEngine {
	gameEngine := &GameEngine{
		InputChannel: make(chan models.UserResponse, 1000),
	}

	go gameEngine.Listen()

	return gameEngine

}

// Listen listens for user responses on the input channel
func (ge *GameEngine) Listen() {
	for response := range ge.InputChannel {
		if response.IsCorrect {
			// atomic operation
			if atomic.CompareAndSwapInt32(&ge.Winner, 0, 1) {
				ge.mu.Lock()
				fmt.Printf("User %d is the winner!\n", response.UserID)
				ge.UserID = response.UserID
				ge.CorrectCount++
				ge.mu.Unlock()
			} else {
				ge.mu.Lock()
				ge.CorrectCount++
				ge.mu.Unlock()
			}
		} else {
			ge.mu.Lock()
			ge.InCorrectCount++
			ge.mu.Unlock()
		}
	}
}

// user submit
func (ge *GameEngine) Submit(response models.UserResponse) {
	ge.InputChannel <- response
}

// print status
func (ge *GameEngine) PrintStatus() {
	ge.mu.Lock()
	defer ge.mu.Unlock()
	fmt.Printf("Current Winner: %d, Correct Answers: %d, Incorrect Answers: %d\n", ge.UserID, ge.CorrectCount, ge.InCorrectCount)
}
