package db

type Comment struct {
	ID        string `json:"id" gorm:"primaryKey"`
	Content   string `json:"content" gorm:"type:longtext"`
	UserID    string `json:"user_id" gorm:"size:191"`
	ArticleID string `json:"article_id" gorm:"size:191"`


	User    User    `json:"user" gorm:"foreignKey:UserID;references:ID"`
	Article Article `json:"article" gorm:"foreignKey:ArticleID;references:ID"`
}

// 发表评论
func CreateComment(comment Comment) error {
	result := DB.Create(&comment)
	return result.Error
}

//删除评论
func DeleteComment(id string) error {
	result := DB.Where("id = ?", id).Delete(&Comment{})
	return result.Error
}

//根据文章ID查询评论
func GetCommentsByArticleID(articleID string) ([]Comment, error){
	var comments []Comment
	result := DB.Preload("User").Where("article_id = ?", articleID).Find(&comments)
	return comments, result.Error
}