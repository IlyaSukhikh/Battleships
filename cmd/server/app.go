package main

import (
	"battleships/internal/cli"
	"battleships/internal/game"
	"battleships/internal/server"
	"os"
)

type App struct {
	game      *game.Game
	transport *server.HTTPTransport
	io        *cli.Cli
}

func NewApp() *App {
	return &App{
		game.NewGame(),
		server.NewHTTPTransport(),
		cli.NewInputReader(os.Stdin, os.Stdout),
	}
}

func (a *App) Run() error {
	for a.game.Phase != game.PhaseGameOver {
		switch a.game.Phase {
		case game.PhaseSetup:
			a.runSetupPhase()
		case game.PhaseConnecting:
			a.runConnectingPhase()
		case game.PhaseMyTurn:
			a.runMyTurnPhase()
		case game.PhaseEnemyTurn:
			a.runEnemyTurnPhase()
		case game.PhaseGameOver:
			a.showGameOver()
		}
	}

	a.showGameOver()
	return nil
}

func (app *App) runSetupPhase() {
	boardBuilder := cli.NewBoardBuilder(app.io)
	board := boardBuilder.BuildBoard()

	if board != nil {
		app.game.MyBoard = board
		app.game.Phase = game.PhaseConnecting
	}
}

func (app *App) runConnectingPhase() {

	isHost, err := app.io.GetInputWithPrompt("Type 1 to host game or 2 to join: ")

	if err != nil {
		app.io.Printf("Fail to get address %s\n", err)
		return
	}

	switch isHost {
	case "1":
		app.hostGame()
	case "2":
		app.joinGame()
	default:
		app.io.Print("Invalid input\n")
	}
}

func (app *App) joinGame() {

	addr, err := app.io.GetInputWithPrompt("Enter address to connect: ")

	if err != nil {
		app.io.Printf("Fail to get address %s", err)
		return
	}

	result, err := app.transport.Connect(addr)

	if err != nil {
		app.io.Printf("Fail to connect %s", err)
		return
	}

	app.game.Phase = game.PhaseEnemyTurn
	app.io.Printf("Sucsessfully connect session: %s with player: %s\n", result.SessionID, result.OpponentID)
}

func (app *App) hostGame() {
	addr, err := server.GenerateLocalAdress()

	if err != nil {
		app.io.Printf("Fail to start local server %s\n", err)
		return
	}

	app.io.Printf("Starting server at: %s waiting to opponent....\n", addr)
	app.transport.Start(addr)

	_, err = app.transport.WaitForHandshake()

	if err != nil {
		app.io.Printf("Fail to establish connection %s", err)
		app.transport.Close()
		return
	}

	app.game.Phase = game.PhaseMyTurn
}

func (app *App) runMyTurnPhase() {

	renderer := cli.NewRenderer(app.io)

	renderer.RenderEnemyGrid(app.game.EnemyGrid)

	point, err := app.io.GetShotCoordinate()

	if err != nil {
		app.io.Printf("Eror %s", err)
		return
	}

	result, err := app.transport.SendShot(point)

	if err != nil {
		app.io.Printf("Fail to shot with error %s\n", err)
		return
	}

	err = app.game.EnemyGrid.Shot(point, result)

	if err != nil {
		app.io.Printf("Fail to register shot with error %s\n", err)
		return
	}

	switch result {
	case game.ShotHit:
		app.io.Print("Hit!")
	case game.ShotMiss:
		app.io.Print("Miss!")
		app.game.Phase = game.PhaseEnemyTurn
	case game.ShotSunk:
		app.io.Print("Sunk!")

		if app.game.EnemyGrid.IsAllSunk() {
			app.game.IsWinner = true
			app.game.GameOverReason = "You Won!"
			app.game.Phase = game.PhaseGameOver
		}

	case game.ShotInvalid:
		app.io.Print("Invalid shot :(")
	}
}

func (app *App) runEnemyTurnPhase() {

	app.io.Print("\n⏳ ENEMY TURN - Waiting...\n")

	for app.game.Phase == game.PhaseEnemyTurn {
		shotEvent := <-app.transport.IncomingShots()

		result := app.game.MyBoard.ApplyEnemyShot(shotEvent.Point)

		app.transport.RespondToShot(shotEvent.Response, result)

		switch {
		case result == game.ShotSunk && app.game.MyBoard.IsAllSunk():
			app.game.IsWinner = false
			app.game.GameOverReason = "You Lose!"
			app.game.Phase = game.PhaseGameOver
		case result == game.ShotMiss:
			app.game.Phase = game.PhaseMyTurn
		default:
			app.game.Phase = game.PhaseEnemyTurn
		}
	}
}

func (app *App) showGameOver() {
	app.io.Printf("Game Over! %s\n", app.game.GameOverReason)
	app.transport.Close()
	os.Exit(0)
}
