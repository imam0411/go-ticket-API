package routes

import (
    "go-ticket-api/controllers"
    "go-ticket-api/middleware"

    "github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
    r := gin.Default()

    r.POST("/login", controllers.Login)

    auth := r.Group("/")
    auth.Use(middleware.AuthMiddleware())
    {
        auth.POST("/schedules", controllers.CreateSchedule)
        auth.GET("/schedules", controllers.GetSchedules)
        auth.GET("/schedules/:id", controllers.GetScheduleByID)
        auth.PUT("/schedules/:id", controllers.UpdateSchedule)
        auth.DELETE("/schedules/:id", controllers.DeleteSchedule)
    }

    return r
}
