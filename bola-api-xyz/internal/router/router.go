package router

import (
	"bola-api-xyz/internal/handler"
	"bola-api-xyz/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	authHandler *handler.AuthHandler,
	cityHandler *handler.CityHandler,
	teamHandler *handler.TeamHandler,
	playerHandler *handler.PlayerHandler,
	matchHandler *handler.MatchHandler,
) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api/v1")
	{
		api.POST("/login", authHandler.Login)

		protected := api.Group("/")
		protected.Use(middleware.JWTAuthMiddleware())
		{
			protected.GET("/profile", authHandler.Profile)

			cities := protected.Group("/cities")
			{
				cities.GET("/", cityHandler.List)
				cities.POST("/", cityHandler.Create)
				cities.GET("/:id", cityHandler.GetByID)
				cities.PUT("/:id", cityHandler.Update)
				cities.DELETE("/:id", cityHandler.Delete)
			}

			teams := protected.Group("/teams")
			{
				teams.GET("/", teamHandler.List)
				teams.POST("/", teamHandler.Create)
				teams.GET("/:id", teamHandler.GetByID)
				teams.PUT("/:id", teamHandler.Update)
				teams.DELETE("/:id", teamHandler.Delete)
			}

			players := protected.Group("/players")
			{
				players.GET("/", playerHandler.List)
				players.POST("/", playerHandler.Create)
				players.GET("/:id", playerHandler.GetByID)
				players.PUT("/:id", playerHandler.Update)
				players.DELETE("/:id", playerHandler.Delete)
			}

			matches := protected.Group("/matches")
			{
				matches.GET("/", matchHandler.List)
				matches.GET("/teams/:id", matchHandler.ListInTeam)
				matches.POST("/", matchHandler.Create)
				matches.GET("/:id", matchHandler.GetByID)
				matches.PUT("/:id", matchHandler.Update)
				matches.DELETE("/:id", matchHandler.Delete)

				goals := matches.Group("/goals")
				{
					goals.POST("/", matchHandler.AddGoal)
					goals.PUT("/:id", matchHandler.UpdateGoal)
					goals.DELETE("/:id", matchHandler.DeleteGoal)
				}
			}
		}
	}

	return r
}
