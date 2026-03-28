package main

import (
	"blog/db"
	"log"
	"net/http"

	"blog/middlewares"
	"blog/views"
)

func main() {
	db.Init()
	db.InitRedis()

	go views.StartArticleLikeUpdater()

	// 把本地 images 目录暴露成静态资源。
	// 这样头像上传到 images/portraits 后，就可以通过 http://127.0.0.1/images/... 直接访问。
	http.Handle("/images/", http.StripPrefix("/images/", http.FileServer(http.Dir("images"))))

	//创建用户接口
	http.HandleFunc("/user/register", views.HandleCreateUser)

	//查看用户列表
	http.HandleFunc("/user/users", views.HandleGetUsers)

	//查看用户详情接口
	http.HandleFunc("/user/detail/", views.HandleGetUserDetail)

	//登录接口
	http.HandleFunc("/user/login", views.HandleLogin)

	//编辑用户信息
	http.HandleFunc("/user/update", views.HandleUpdateUser)

	// 上传用户头像接口。
	// 使用鉴权中间件，只有带着有效 JWT 的用户才能访问。
	http.HandleFunc("/user/portrait/upload", middlewares.AuthMiddleware(views.HandleUploadUserPortrait))

	//删除用户接口
	http.HandleFunc("/user/delete", views.HandleDeleteUser)

	//创建文章接口
	http.HandleFunc("/article/create", views.HandleCreateArticle)

	//查看文章列表,这个接口需要用户登录后才能访问，所以我们使用了AuthMiddleware中间件来验证用户的身份，只有当用户提供了有效的token时才能访问这个接口。
	http.HandleFunc("/article/articles", middlewares.AuthMiddleware(views.HandleGetArticles))

	//查看文章详情接口
	http.HandleFunc("/article/detail/", middlewares.AuthMiddleware(views.HandleGetArticleDetail))

	//修改文章接口
	http.HandleFunc("/article/update", middlewares.AuthMiddleware(views.HandleUpdateArticle))

	//删除文章接口
	http.HandleFunc("/article/delete", middlewares.AuthMiddleware(views.HandleDeleteArticle))

	//点赞文章接口
	http.HandleFunc("/article/like/", middlewares.AuthMiddleware(views.HandleLikeArticle))

	//获取文章点赞数接口
	http.HandleFunc("/article/likes/", middlewares.AuthMiddleware(views.HandleGetArticleLikes))

	//查看评论列表接口,URL格式为/comment/comments/?article_id=xxx
	http.HandleFunc("/comment/comments/", views.HandleGetCommentsByArticleID)

	//创建评论接口
	http.HandleFunc("/comment/create", views.HandleCreateComment)

	//删除评论接口
	http.HandleFunc("/comment/delete", views.HandleDeleteComment)

	//搜索文章接口
	http.HandleFunc("/article/filter/", views.HandleFiltArticles)

	log.Println("Server is running on http://localhost:80")
	log.Fatal(http.ListenAndServe(":80", nil))
}
