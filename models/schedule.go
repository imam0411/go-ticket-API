package models

import (
    "gorm.io/gorm"
    "time"
)

type Schedule struct {
    gorm.Model
    CinemaBranchID uint      `json:"cinema_branch_id"`
    MovieTitle     string    `json:"movie_title"`
    ShowDate       time.Time `json:"show_date"`
    StartTime      string    `json:"start_time"`
    EndTime        string    `json:"end_time"`
}
