package db

import (
	"fmt"
	"log"

	mysqlDriver "gorm.io/driver/mysql"
	"gorm.io/gorm"
)

const (
	mysqlHost     = "127.0.0.1"
	mysqlPort     = "3306"
	mysqlUser     = "root"
	mysqlPassword = "wangyu123456"
	mysqlDatabase = "blog"
)

// 全局数据库连接对象
var DB *gorm.DB

// 生成DSN字符串，用于连接MySQL服务器（不指定数据库）
func mysqlRootDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local",
		mysqlUser, mysqlPassword, mysqlHost, mysqlPort)
}

// 生成DSN字符串，用于连接MySQL服务器并指定数据库
func mysqlBlogDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		mysqlUser, mysqlPassword, mysqlHost, mysqlPort, mysqlDatabase)
}

func Init() {
	// 连接MySQL服务器（不指定数据库），以便创建数据库
	rootDB, err := gorm.Open(mysqlDriver.Open(mysqlRootDSN()), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("failed to connect mysql server: %v", err))
	}

	// 创建数据库时，指定字符集和排序规则以支持中文和表情符号
	if err := rootDB.Exec("CREATE DATABASE IF NOT EXISTS `" + mysqlDatabase + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci").Error; err != nil {
		panic(fmt.Sprintf("failed to create database %s: %v", mysqlDatabase, err))
	}

	// 连接到指定数据库
	DB, err = gorm.Open(mysqlDriver.Open(mysqlBlogDSN()), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("failed to connect mysql database: %v", err))
	}
	
	// 自动迁移，创建表结构
	if err := DB.AutoMigrate(&User{}, &Article{}, &Comment{}, &ArticleLike{}, &CommentLike{}); err != nil {
		panic(fmt.Sprintf("failed to auto migrate mysql tables: %v", err))
	}

	// 验证表是否创建成功
	if DB.Migrator().HasTable(&User{}) {
		log.Printf("✓ users table created successfully")
	}
	if DB.Migrator().HasTable(&Article{}) {
		log.Printf("✓ articles table created successfully")
	}
	if DB.Migrator().HasTable(&Comment{}) {
		log.Printf("✓ comments table created successfully")
	}
	if DB.Migrator().HasTable(&ArticleLike{}) {
		log.Printf("✓ article_likes table created successfully")
	}
	if DB.Migrator().HasTable(&CommentLike{}) {
		log.Printf("✓ comment_likes table created successfully")
	}
}

