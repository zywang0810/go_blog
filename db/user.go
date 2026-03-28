package db

type User struct {
	ID       string `json:"id" gorm:"primaryKey"`
	Portrait string `json:"portrait" gorm:"default:https://pica.zhimg.com/v2-535ba3162ee5de2cc610993ab0e3a288_1440w.jpg"`
	Username string `json:"username" gorm:"size:191;uniqueIndex"`
	Password string `json:"password" gorm:"size:255"`
}

// 用户注册
func CreateUser(user User) error {
	result := DB.Create(&user)
	return result.Error
}

// 数据库查看用户
func GetAllUsers() ([]User, error) {
	var users []User
	result := DB.Find(&users)
	return users, result.Error
}

// 根据ID查询用户
func GetUserByID(id string) (User, error) {
	var user User
	result := DB.Where("id = ?", id).First(&user)
	return user, result.Error
}

// 根据用户名查询用户
func GetUserByUsername(username string) (User, error) {
	var user User
	result := DB.Where("username = ?", username).First(&user)
	return user, result.Error
}

// 数据库更新User
func UpdateUser(user User) error {
	result := DB.Save(&user)
	return result.Error
}

// UpdateUserPortrait 只更新用户头像字段。
// 这里单独拆一个函数，而不是继续复用 Save，原因是 Save 会把整个 user 结构体写回数据库。
// 头像上传场景只需要改 portrait 一列，单独更新可以避免把别的字段误覆盖掉。
func UpdateUserPortrait(id string, portrait string) error {
	result := DB.Model(&User{}).Where("id = ?", id).Update("portrait", portrait)
	return result.Error
}

// 数据库删除User
func DeleteUser(id string) error {
	// 删除用户时，首先删除与该用户相关的文章
	if err := DB.Where("user_id = ?", id).Delete(&Article{}).Error; err != nil {
		return err
	}
	result := DB.Where("id = ?", id).Delete(&User{})
	return result.Error
}
