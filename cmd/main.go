package main

import (
	"game_engine_with_user_simulation/engine"
	"game_engine_with_user_simulation/game"
	"game_engine_with_user_simulation/simulator"
	"time"
)

func main() {

	gameEngine := engine.NewGameEngine()
	gameServer := game.NewGameAPIServer(gameEngine)

	go gameServer.StartGame(":4004")

	time.Sleep(1 * time.Second)

	// Simulate 1000 users submitting answers to the game server
	simulator.StartSimulation(1000, "http://localhost:4004/submit")

	time.Sleep(3 * time.Second)
	gameEngine.PrintStatus()

}
