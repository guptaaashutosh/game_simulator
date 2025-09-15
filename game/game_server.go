package game

import (
	"encoding/json"
	"fmt"
	"game_engine_with_user_simulation/engine"
	"game_engine_with_user_simulation/models"
	"log"
	"net/http"
)

type GameAPIServer struct {
	engine *engine.GameEngine
}

func NewGameAPIServer(engine *engine.GameEngine) *GameAPIServer {
	return &GameAPIServer{
		engine: engine,
	}
}

// start game
func (gs *GameAPIServer) StartGame(address string) {
	http.HandleFunc("/submit", gs.HandleUserSubmission)
	fmt.Printf("API server running on %s\n", address)
	log.Fatal(http.ListenAndServe(address, nil))
}

// handle user submission
func (gs *GameAPIServer) HandleUserSubmission(w http.ResponseWriter, r *http.Request) {
	var userRes models.UserResponse
	if err := json.NewDecoder(r.Body).Decode(&userRes); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	// submit to game engine
	go gs.engine.Submit(userRes)

	// respond to user
	w.WriteHeader(http.StatusOK)
}
