package model

import "gorm.io/gorm"

type Book struct {
	gorm.Model

	Title           string `gorm:"type:varchar(255);not null;index:idx_title;comment:书名"`
	Author          string `gorm:"type:varchar(255);not null;index:idx_author;comment:作者"`
	ISBN            string `gorm:"type:char(13);uniqueIndex;not null;comment:国际标准书号ISBN-13"`
	Category        string `gorm:"type:varchar(255);default:其他;comment:分类"`
	TotalCopies     uint   `gorm:"comment:总副本数"`
	AvailableCopies uint   `gorm:"comment:可借副本数"`
}
