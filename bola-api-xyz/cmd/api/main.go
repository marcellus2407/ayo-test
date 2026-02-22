package main

import (
	"bola-api-xyz/internal/config"
	"bola-api-xyz/internal/handler"
	"bola-api-xyz/internal/router"
	"bola-api-xyz/internal/service"
	"log"
)

func main() {
	config.LoadAppConfig()
	config.LoadJWTConfig()
	config.ConnectDB()

	jwtService := service.NewJWTService()
	authService := service.NewAuthService(jwtService)
	authHandler := handler.NewAuthHandler(authService)

	cityService := service.NewCityService()
	cityHandler := handler.NewCityHandler(cityService)

	teamService := service.NewTeamService()
	teamHandler := handler.NewTeamHandler(teamService)

	playerService := service.NewPlayerService()
	playerHandler := handler.NewPlayerHandler(playerService)

	matchService := service.NewMatchService()
	matchHandler := handler.NewMatchHandler(matchService)

	r := router.SetupRouter(
		authHandler,
		cityHandler,
		teamHandler,
		playerHandler,
		matchHandler,
	)

	log.Fatal(r.Run(":" + config.AppPort))
}
