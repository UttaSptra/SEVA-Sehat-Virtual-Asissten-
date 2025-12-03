package models

import "gorm.io/gorm"

type User struct {
    gorm.Model
    Name     string `json:"name"`
    Email    string `gorm:"unique" json:"email"`
    Password string `json:"-"`
    Age      int    `json:"age"`
    Weight   float64 `json:"weight"`
    Height   float64 `json:"height"`
    Activity string `json:"activity"`
}