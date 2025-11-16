package models

// Post — пост, к которому можно оставлять комментарии.
type Post struct {
	ID            string    `gorm:"primary_key"`
	Title         string    `gorm:"type:varchar(255);not null"`
	Content       string    `gorm:"type:text;not null"`
	AllowComments bool      `gorm:"default:true"`
	Comments      []Comment `gorm:"foreignkey:PostID"`
}

// Comment — комментарий с поддержкой вложенности.
type Comment struct {
	ID       string    `gorm:"primary_key"`
	Content  string    `gorm:"type:varchar(2000);not null"`
	PostID   string    `gorm:"index;not null"`
	ParentID *string   `gorm:"index"`
	Replies  []Comment `gorm:"foreignkey:ParentID"`
}
