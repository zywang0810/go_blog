package views

import (
	"blog/db"
	"log"
	"encoding/json"
	"net/http"
	"github.com/google/uuid"
)


func HandleCreateComment(w http.ResponseWriter, r *http.Request) {
	//1.读取前端参数，把JSON格式的参数转化成map对象
	params := map[string]string{}

	//2.获取参数
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	//3.处理参数
	articleID := params["article_id"]
	content := params["content"]
	userID := params["user_id"]

	//生成ID
	id := uuid.New().String()

	if articleID == "" || content == "" || userID == "" {
		http.Error(w, "Article ID, content and user_id are required", 400)
		return
	}

	//4.验证文章是否存在
	if _, err := db.GetArticleByID(articleID); err != nil {
		http.Error(w, "Article not found", 404)
		return
	}

	//5.创建评论
	comment := db.Comment{
		ID:        id,
		ArticleID: articleID,
		UserID:    userID,
		Content:   content,
	}
	if err := db.DB.Create(&comment).Error; err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	//6.返回结果
	response := map[string]string{"success": "true"}
	json.NewEncoder(w).Encode(response)
}

func HandleDeleteComment(w http.ResponseWriter, r *http.Request) {
	//1.读取前端参数，把JSON格式的参数转化成map对象
	params := map[string]string{}

	//2.获取参数
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	//3.处理参数
	id := params["id"]
	if id == "" {
		http.Error(w, "Comment ID is required", 400)
		return
	}
	//4.删除评论
	if err := db.DeleteComment(id); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
}

func HandleGetCommentsByArticleID(w http.ResponseWriter, r *http.Request) {
	//1.从URL中获取文章ID,URL格式为/comment/comments/?article_id=xxx
	id := r.URL.Query().Get("article_id")
	log.Println("Article ID:", id)

	//2.根据文章ID查询数据库，获取评论列表
	comments, err := db.GetCommentsByArticleID(id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	//3.返回评论列表
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(comments); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
}
