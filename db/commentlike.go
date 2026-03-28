package db

type CommentLike struct {
	ID        string `json:"id" gorm:"primaryKey"`
	UserID    string `json:"user_id" gorm:"size:191"`
	CommentID string `json:"comment_id" gorm:"size:191"`
	User    User    `json:"user" gorm:"foreignKey:UserID;references:ID"`
	Comment Comment `json:"comment" gorm:"foreignKey:CommentID;references:ID"`
}

//给评论点赞
func CreateCommentLike(commentLike CommentLike) error{
	result := DB.Create(&commentLike)
	return result.Error
}

//取消评论点赞
func DeleteCommentLike(id string) error{
	result := DB.Where("id = ?", id).Delete(&CommentLike{})
	return result.Error
}