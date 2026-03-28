package views

import (
	"blog/db"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/go-redis/redis"
)

// 文章相关接口
var cacheKey = "articles"

func HandleCreateArticle(w http.ResponseWriter, r *http.Request) {
	//1.读取前端参数，把JSON格式的参数转化成map对象
	params := map[string]string{}

	//2.获取参数
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	//3.处理参数
	title := params["title"]
	image := params["image"]
	content := params["content"]
	userID := params["user_id"]
	createAt := time.Now()
	category := params["category"]

	if title == "" || content == "" || userID == "" {
		http.Error(w, "Title, content and user_id are required", 400)
		return
	}

	//4.生成ID
	id := uuid.New().String()

	//5.创建文章对象
	article := db.Article{
		ID:        id,
		Title:     title,
		Image:     image,
		Content:   content,
		UserID:    userID,
		CreatedAt: createAt,
		Category:  category,
	}

	//6.保存文章
	if err := db.CreateArticle(article); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	//7.创建文章的时候删除Redis中的文章列表缓存，让下一次查询文章列表的时候能够从数据库中获取最新的数据
	if err := db.RedisClient.Del(cacheKey).Err(); err != nil {
		http.Error(w, "Failed to clear article cache", 500)
		return
	}

	//8.返回结果
	w.WriteHeader(200)
	response := map[string]string{"success": "true"}
	json.NewEncoder(w).Encode(response)
}

func HandleGetArticles(w http.ResponseWriter, r *http.Request) {
	// 先尝试从Redis缓存中获取文章列表
	cashedData, err := db.RedisClient.Get(cacheKey).Result() 

	// 如果缓存未命中（即键不存在）,或缓存已过期，则从数据库查询文章列表，并将结果存入Redis缓存
	if err == redis.Nil {
		// 1.查询数据库获取文章列表
		articles, err := db.GetAllArticles()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		// 将文章列表转换成JSON格式的字符串，以便存储在Redis中
		jsonArticle, err := json.Marshal(articles)
		if err != nil {
			log.Printf("Failed to marshal articles for caching: %v", err)
			return
		}

		// 将JSON格式的文章列表存储在Redis中，设置过期时间为10分钟
		if err := db.RedisClient.Set(cacheKey, jsonArticle, 10*time.Minute).Err(); err != nil {
			log.Printf("Failed to cache articles in Redis: %v", err)
		}

		// 2.返回结果		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		if err := json.NewEncoder(w).Encode(articles); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
	}else if err != nil {
		http.Error(w, "Failed to get articles from cache", 500)
		return
	}else {
		// 如果Redis中有数据，则直接返回缓存中的数据
		var articles []db.Article

		articlesData := []byte(cashedData) // 将字符串转换成字节切片，以便进行JSON解码
		// 将JSON格式的字符串解码成文章列表对象
		if err := json.Unmarshal(articlesData, &articles); err != nil {
			http.Error(w, "Failed to parse cached articles", 500)
			return
		}

		// 返回缓存中的文章列表数据给前端
		if err := json.NewEncoder(w).Encode(articles); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
}

func HandleUpdateArticle(w http.ResponseWriter, r *http.Request) {
	//1.读取前端参数，把JSON格式的参数转化成map对象
	params := map[string]string{}

	//2.获取参数
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	//3.处理参数
	id := params["id"]
	title := params["title"]
	image := params["image"]
	content := params["content"]
	userID := params["user_id"]
	category := params["category"]
	if id == "" || title == "" || content == "" || userID == "" {
		http.Error(w, "ID, title, content and user_id are required", 400)
		return
	}
	//4.创建文章对象
	article := db.Article{
		ID:      id,
		Title:   title,
		Image:   image,
		Content: content,
		UserID:  userID,
		Category: category,

	}

	//5.更新文章信息
	if err := db.UpdateArticle(article); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	//6.返回结果
	w.WriteHeader(200)
	w.Write([]byte("Article updated successfully"))

}

func HandleDeleteArticle(w http.ResponseWriter, r *http.Request) {
	//1.读取前端参数，把JSON格式的参数转化成map对象
	params := map[string]string{}

	//2.获取参数
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	//3.处理参数
	id := params["id"]

	//4.删除文章
	if err := db.DeleteArticle(id); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	//5.返回结果
	w.WriteHeader(200)
	response := map[string]string{"success": "true"}
	json.NewEncoder(w).Encode(response)
}

func HandleGetArticleDetail(w http.ResponseWriter, r *http.Request) {
	//1.从URL中获取文章ID
	id := r.URL.Path[len("/article/detail/"):] // 提取URL中的ID部分
	log.Println("Article ID:", id)

	//2.根据文章ID查询数据库，获取文章详情
	article, err := db.GetArticleByID(id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	//3.返回文章详情给前端
	if err := json.NewEncoder(w).Encode(article); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(200)
}

func HandleLikeArticle(w http.ResponseWriter, r *http.Request) {
	//1.读取前端参数，把JSON格式的参数转化成map对象
	params := map[string]string{}

	//2.获取参数
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	//3.处理参数
	id := params["id"]
	log.Println("Article ID to like:", id)

	//4.点赞数+1
	if err := db.LikeArticle(id); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	//5.返回结果
	w.WriteHeader(200)
	response := map[string]string{"success": "true"}
	json.NewEncoder(w).Encode(response)
}

func HandleGetArticleLikes(w http.ResponseWriter, r *http.Request) {
	//1.从URL中获取文章ID
	id := r.URL.Path[len("/article/likes/"):] // 提取URL中的ID部分
	log.Println("Article ID:", id)

	//2.根据文章ID查询Redis，获取点赞数
	likes, err := db.GetArticleLikes(id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	//3.返回点赞数给前端
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	response := map[string]int{"likes": likes}
	json.NewEncoder(w).Encode(response)
}

// 定时从Redis同步点赞数到数据库
func syncLikesToDB() error {
	// 1. 获取所有匹配的 Redis key
	// cursor是游标，初始值为0，pattern 用于匹配文章点赞数的 key 格式，keys 用于存储所有匹配的 key
	var cursor uint64
	pattern := "article:*:likes"
	var keys []string

	for {
		var ks []string
		var err error
		ks, cursor, err = db.RedisClient.Scan(cursor, pattern, 1000).Result()
		if err != nil {
			return fmt.Errorf("scan redis keys failed: %v", err)
		}
		keys = append(keys, ks...)

		if cursor == 0 {
			break
		}
	}

	if len(keys) == 0 {
		return nil
	}

	// 2. 批量获取所有点赞数
	values, err := db.RedisClient.MGet(keys...).Result()
	if err != nil {
		return fmt.Errorf("mget redis values failed: %v", err)
	}

	// 3. 批量更新数据库
	for i, key := range keys {
		// 从 key 中提取文章ID，如 "article:uuid:likes" -> uuid
		parts := strings.Split(key, ":")
		if len(parts) != 3 || parts[0] != "article" || parts[2] != "likes" {
			log.Printf("invalid key format: %s", key)
			continue
		}
		articleID := parts[1]

		// 把字符串转换成整数，如果转换失败，默认点赞数为0
		likeCount := 0
		if values[i] != nil {
			fmt.Sscanf(values[i].(string), "%d", &likeCount)
		}

		// 使用 UPDATE ... WHERE 更新，防止数据竞争
		err = db.DB.Exec("UPDATE articles SET likes = ? WHERE id = ?",
			likeCount, articleID).Error
		if err != nil {
			log.Printf("update article %s failed: %v", articleID, err)
		}
	}

	log.Printf("同步完成，处理了 %d 篇文章", len(keys))
	return nil
}

// 定时同步任务
func StartArticleLikeUpdater() {
	// 每30分钟同步一次点赞数据到数据库
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			log.Println("开始同步点赞数据...")
			if err := syncLikesToDB(); err != nil {
				log.Printf("同步失败: %v", err)
			}
		}
	}
}


func HandleFiltArticles(w http.ResponseWriter, r *http.Request) {
	//1.从URL中获取search关键词,URL格式为/article/filter/?search=xxx&&category=xxx
	query := r.URL.Query().Get("search")
	category := r.URL.Query().Get("category")
	
	log.Println("Search query:", query)
	log.Println("Category query:", category)

	//2.根据关键词查询数据库，获取匹配的文章列表
	articles, err := db.FiltArticles(query, category)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	//3.返回匹配的文章列表给前端
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	if err := json.NewEncoder(w).Encode(articles); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

}

