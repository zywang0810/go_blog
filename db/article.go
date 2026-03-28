package db

import (
	"log"
	"time"
	"github.com/go-redis/redis"
)

type Article struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"size:255"`
	Image     string    `json:"image" gorm:"size:255"`
	Content   string    `json:"content" gorm:"type:longtext"`
	CreatedAt time.Time `json:"created_at"` // 自动填充，创建时间自动设置为当前时间
	UpdatedAt time.Time `json:"updated_at"` // 自动填充，更新时间自动设置为当前时间
	Likes     int       `json:"likes"`
	// 文章类型，分为穿搭美食彩妆影视职场情感家居游戏旅行健身
	Category string `json:"category" gorm:"size:50"`


	UserID string `json:"user_id" gorm:"size:191"`
	User   User   `json:"user" gorm:"foreignKey:UserID;references:ID"`
}

// 数据库创建Article
func CreateArticle(article Article) error {
	result := DB.Create(&article)
	return result.Error
}

// 数据库查看Article
func GetAllArticles() ([]Article, error) {
	var articles []Article
	result := DB.Preload("User").Find(&articles) // Preload("User")表示在查询Article的同时也查询关联的User数据，并将结果填充到Article结构体中的User字段中
	return articles, result.Error
}

// 根据ID查询Article
func GetArticleByID(id string) (Article, error) {
	var article Article
	result := DB.Preload("User").Where("id = ?", id).First(&article)
	log.Printf("Queried Article: %+v\n", article) // 打印查询结果
	return article, result.Error
}

// 根据UserID查询Article
func GetArticlesByUserID(userID string) ([]Article, error) {
	var articles []Article
	result := DB.Preload("User").Where("user_id = ?", userID).Find(&articles)
	log.Printf("Queried Articles for UserID %s: %+v\n", userID, articles) // 打印查询结果
	return articles, result.Error
}

// 数据库更新Article
func UpdateArticle(article Article) error {
	result := DB.Save(&article)
	return result.Error
}

// 数据库删除Article
func DeleteArticle(id string) error {
	result := DB.Where("id = ?", id).Delete(&Article{})
	return result.Error
}

// Redis增加Article的点赞数
func LikeArticle(id string) error {
	// 使用Redis来实现点赞功能，避免频繁更新数据库导致性能问题
	likeKey := "article:" + id + ":likes"
	// 使用Redis的INCR命令来增加点赞数，如果键不存在，INCR会自动创建并初始化为0，然后再增加1
	if err := RedisClient.Incr(likeKey).Err(); err != nil {
		// 如果Redis操作失败，回退到数据库更新的方式
		var article Article
		if err := DB.Where("id = ?", id).First(&article).Error; err != nil {
			return err
		}
		article.Likes++
		result := DB.Save(&article)
		return result.Error
	}
	return nil
}

// 从Redis获取Article的点赞数
func GetArticleLikes(id string) (int, error){
	// 从Redis获取点赞数，如果Redis中没有数据，则返回0
	likeKey := "article:" + id + ":likes"
	// 使用Redis的GET命令来获取点赞数，如果键不存在，GET会返回一个错误，我们可以捕获这个错误并返回0
	likes, err := RedisClient.Get(likeKey).Int()
	if err == redis.Nil{
		likes = 0
	}else if err != nil {
		// 如果Redis操作失败，回退到数据库查询的方式
		var article Article
		if err := DB.Where("id = ?", id).First(&article).Error; err != nil {
			return 0, err
		}
		likes = article.Likes
	}
	return likes, nil
}

func FiltArticles(keyword string, category string) ([]Article, error) {
	// 根据search关键词和category类型查询数据库，获取匹配的文章列表
	var articles []Article
	query := DB.Preload("User")

	if keyword != "" {
		query = query.
			Joins("JOIN users ON users.id = articles.user_id").
			Where("articles.title LIKE ? OR articles.content LIKE ? OR users.username LIKE ?", "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}

	if category != "" {
		query = query.Where("articles.category = ?", category)
	}

	result := query.Find(&articles)
	return articles, result.Error
}

