package controllers

import (
    "net/http"
    "strconv"


    "go-ticket-api/config"
    "go-ticket-api/models"

    "github.com/gin-gonic/gin"
)

func CreateSchedule(c *gin.Context) {
    var input models.Schedule
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if err := config.DB.Create(&input).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, input)
}

func GetSchedules(c *gin.Context) {
    var schedules []models.Schedule
    config.DB.Find(&schedules)
    c.JSON(http.StatusOK, schedules)
}

func GetScheduleByID(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    var schedule models.Schedule
    if err := config.DB.First(&schedule, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Schedule not found"})
        return
    }
    c.JSON(http.StatusOK, schedule)
}

func UpdateSchedule(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    var schedule models.Schedule
    if err := config.DB.First(&schedule, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Schedule not found"})
        return
    }

    var input models.Schedule
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    schedule.CinemaBranchID = input.CinemaBranchID
    schedule.MovieTitle = input.MovieTitle
    schedule.ShowDate = input.ShowDate
    schedule.StartTime = input.StartTime
    schedule.EndTime = input.EndTime

    config.DB.Save(&schedule)
    c.JSON(http.StatusOK, schedule)
}

func DeleteSchedule(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    if err := config.DB.Delete(&models.Schedule{}, id).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": "Schedule deleted"})
}
