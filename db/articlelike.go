package db

type ArticleLike struct {
	ID        string `json:"id" gorm:"primaryKey"`
	UserID    string `json:"user_id" gorm:"size:191"`
	ArticleID string `json:"article_id" gorm:"size:191"`
	User      User    `json:"user" gorm:"foreignKey:UserID;references:ID"`
	Article   Article `json:"article" gorm:"foreignKey:ArticleID;references:ID"`
}

