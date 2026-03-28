package views

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/google/uuid"

	"blog/db"
)

const (
	// portraitStorageDir 是头像文件实际落盘的目录。
	// 现在先存在当前项目机器的 images/portraits 下，后面如果要迁移到专门的头像服务器，
	// 只需要把“保存文件”的逻辑和“生成访问 URL”的逻辑替换掉即可。
	portraitStorageDir = "images/portraits"

	// portraitPublicBaseURL 是前端访问头像时使用的基础地址。
	// 这里故意写成 127.0.0.1，和你的需求保持一致，后续切头像服务器时也只需要改这里。
	portraitPublicBaseURL = "http://127.0.0.1/images/portraits"
)

// sha256加密函数
func sha256Encrypt(password string) string {
	hash := sha256.New()
	hash.Write([]byte(password))
	return hex.EncodeToString(hash.Sum(nil))
}

func HandleCreateUser(w http.ResponseWriter, r *http.Request) {
	//1.读取前端参数，把JSON格式的参数转化成map对象
	params := map[string]string{}

	//2.获取参数
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	//3.处理参数，对密码进行sha256加密
	username := params["username"]
	password := params["password"]

	//4.生成ID
	id := uuid.New().String()

	//5.创建用户对象
	user := db.User{
		ID:       id,
		Username: username,
		Password: sha256Encrypt(password),
	}
	if err := db.CreateUser(user); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	//6.返回结果
	w.WriteHeader(200)
	response := map[string]string{"success": "true"}
	json.NewEncoder(w).Encode(response)
}

func HandleGetUsers(w http.ResponseWriter, r *http.Request) {
	// 1.查询数据库获取用户列表
	users, err := db.GetAllUsers()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	//2.返回结果
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	if err := json.NewEncoder(w).Encode(users); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	log.Printf("Returned %d users", len(users))
}

func HandleUpdateUser(w http.ResponseWriter, r *http.Request) {
	//1.读取前端参数，把JSON格式的参数转化成map对象
	params := map[string]string{}

	//2.获取参数
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	//3.处理参数
	id := params["id"]
	portrait := params["portrait"]
	if portrait == "" {
		portrait = "https://pica.zhimg.com/v2-535ba3162ee5de2cc610993ab0e3a288_1440w.jpg"
	} // 默认头像URL
	username := params["username"]
	password := params["password"]

	//4.创建用户对象
	user := db.User{
		ID:       id,
		Username: username,
		Password: password,
		Portrait: portrait,
	}

	//5.更新用户信息
	if err := db.UpdateUser(user); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	//更新JWT
	token, err := GenerateJWT(user.ID, user.Username)
	if err != nil {
		http.Error(w, "Failed to generate token", 500)
		return
	}

	//6.返回结果
	response := map[string]string{"success": "true", "token": token}
	json.NewEncoder(w).Encode(response)

}

func HandleDeleteUser(w http.ResponseWriter, r *http.Request) {
	//1.读取前端参数，把JSON格式的参数转化成map对象
	params := map[string]string{}

	//2.获取参数
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	//3.处理参数
	id := params["id"]

	//4.删除用户
	if err := db.DeleteUser(id); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	//5.返回结果
	w.WriteHeader(200)
	response := map[string]string{"success": "true"}
	json.NewEncoder(w).Encode(response)
}

func HandleLogin(w http.ResponseWriter, r *http.Request) {
	//1.读取前端参数，把JSON格式的参数转化成map对象
	params := map[string]string{}

	//2.获取参数
	err := json.NewDecoder(r.Body).Decode(&params)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	//3.处理参数
	username := params["username"]
	password := sha256Encrypt(params["password"])

	//4.验证用户信息
	user, err := db.GetUserByUsername(username)
	if err != nil {
		http.Error(w, "User not found", 404)
		return
	}

	if user.Password != password {
		http.Error(w, "Invalid password", 401)
		return
	}

	// 5.生成 JWT（替代原来的服务端 session）。
	// token 内包含 user_id 和 username，前端后续通过 Authorization Header 传回。
	token, err := GenerateJWT(user.ID, user.Username)
	if err != nil {
		http.Error(w, "Failed to generate token", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(200)

	// 6.返回 JSON 响应。
	// token 格式为 "Bearer <jwt>"，前端可直接存储并在请求头中复用。
	response := map[string]string{"success": "true", "token": token}
	json.NewEncoder(w).Encode(response)
}

func HandleLogout(w http.ResponseWriter, r *http.Request) {}

func HandleGetUserDetail(w http.ResponseWriter, r *http.Request) {
	//1.从URL中获取用户ID
	id := r.URL.Path[len("/user/detail/"):] // 提取URL中的ID部分
	log.Println("User ID:", id)

	//2.根据用户ID查询数据库，获取用户详情
	user, err := db.GetUserByID(id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	article, err := db.GetArticlesByUserID(id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	//3.返回用户详情给前端
	if err := json.NewEncoder(w).Encode(map[string]interface{}{"user": user, "articles": article}); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(200)
}

// HandleUploadUserPortrait 处理头像上传。
// 整个流程分成 5 步：
// 1. 从 multipart/form-data 中取出用户 id 和图片文件。
// 2. 从 JWT 中解析出当前登录用户 id，确保只能改自己的头像。
// 3. 把图片保存到本机 images/portraits 目录，文件名固定为 portrait_<用户id>。
// 4. 用固定访问地址更新数据库里的 portrait 字段。
// 5. 把新的头像地址返回给前端，前端拿到后立即刷新页面展示。
func HandleUploadUserPortrait(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// ParseMultipartForm 会把普通字段和上传文件都解析出来。
	// 这里限制单次请求最大为 10MB，足够头像使用，也能避免用户误传超大文件。
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "failed to parse multipart form: "+err.Error(), http.StatusBadRequest)
		return
	}

	userID := r.FormValue("user_id")
	if userID == "" {
		http.Error(w, "user_id is required", http.StatusBadRequest)
		return
	}

	// 接口虽然挂了 AuthMiddleware，但这里还是再次读取 JWT 里的 user_id 做强校验。
	// 原因是 AuthMiddleware 当前只校验了 token 是否有效，没有判断“请求里传的 id 是否就是本人”。
	claims, err := ParseJWTClaims(r.Header.Get("Authorization"))
	if err != nil {
		http.Error(w, "invalid token: "+err.Error(), http.StatusUnauthorized)
		return
	}

	claimedUserID, _ := claims["user_id"].(string)
	if claimedUserID == "" || claimedUserID != userID {
		http.Error(w, "you can only upload your own portrait", http.StatusForbidden)
		return
	}

	file, _, err := r.FormFile("portrait")
	if err != nil {
		http.Error(w, "portrait file is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// 先读取前 512 字节，用标准库检测 MIME 类型，防止把非图片文件存成头像。
	head := make([]byte, 512)
	bytesRead, err := file.Read(head)
	if err != nil && err != io.EOF {
		http.Error(w, "failed to read uploaded file: "+err.Error(), http.StatusBadRequest)
		return
	}

	contentType := http.DetectContentType(head[:bytesRead])
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/gif" && contentType != "image/webp" {
		http.Error(w, "unsupported image type, only jpeg/png/gif/webp are allowed", http.StatusBadRequest)
		return
	}

	// 上面读走了文件开头，现在用 MultiReader 把读过的头拼回去，后续写文件时内容才是完整的。
	fullFileReader := io.MultiReader(bytes.NewReader(head[:bytesRead]), file)

	if err := os.MkdirAll(portraitStorageDir, 0o755); err != nil {
		http.Error(w, "failed to create portrait directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	portraitFileName := fmt.Sprintf("portrait_%s", userID)
	portraitFilePath := filepath.Join(portraitStorageDir, portraitFileName)
	tempFilePath := portraitFilePath + ".tmp"

	// 先写临时文件，再 rename 覆盖正式文件。
	// 这样做比直接写目标文件更稳，能避免写到一半时留下损坏头像。
	dst, err := os.Create(tempFilePath)
	if err != nil {
		http.Error(w, "failed to create portrait file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if _, err := io.Copy(dst, fullFileReader); err != nil {
		dst.Close()
		_ = os.Remove(tempFilePath)
		http.Error(w, "failed to save portrait file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := dst.Close(); err != nil {
		_ = os.Remove(tempFilePath)
		http.Error(w, "failed to finalize portrait file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Windows 下 os.Rename 不能直接覆盖已存在的目标文件。
	// 所以这里先尝试删除旧头像；如果旧文件不存在，忽略这个错误即可。
	if err := os.Remove(portraitFilePath); err != nil && !os.IsNotExist(err) {
		_ = os.Remove(tempFilePath)
		http.Error(w, "failed to remove old portrait file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := os.Rename(tempFilePath, portraitFilePath); err != nil {
		_ = os.Remove(tempFilePath)
		http.Error(w, "failed to replace portrait file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 文件名固定不变时，浏览器可能缓存旧头像。
	// 所以这里给访问 URL 加一个版本号查询参数，让每次上传后都能立刻看到新图。
	portraitVersion := strconv.FormatInt(time.Now().UnixNano(), 10)
	portraitURL := fmt.Sprintf("%s/%s?v=%s", portraitPublicBaseURL, portraitFileName, portraitVersion)

	if err := db.UpdateUserPortrait(userID, portraitURL); err != nil {
		http.Error(w, "failed to update portrait in database: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{
		"success":  "true",
		"portrait": portraitURL,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
