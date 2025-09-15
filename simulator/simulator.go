package simulator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"game_engine_with_user_simulation/models"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

func StartSimulation(n int, url string) {
	var wg sync.WaitGroup
	wg.Add(n)

	for i := 0; i < n; i++ {
		go func(userID int) {

			defer wg.Done()
			// Adds a random delay (10–1000ms) to simulate network lag.
			delay := time.Duration(rand.Intn(990)+10) * time.Millisecond
			time.Sleep(delay)

			user := models.UserResponse{
				UserID: userID,
				// Randomly decide if the answer is correct or incorrect
				IsCorrect: rand.Intn(2) == 0,
			}

			// Simulate sending the response to the server
			payload, _ := json.Marshal(user)

			_, err := http.Post(url, "application/json", bytes.NewBuffer(payload))
			if err != nil {
				// log error
				fmt.Printf("User %d: Error submitting response: %v\n", userID, err)
			}

		}(i)
	}

	wg.Wait()
}
