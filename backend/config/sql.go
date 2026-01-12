package config

import (
	"Lib-system/model"
	"fmt"
	"io/ioutil"
	"log"
	"net"
	"os"
	"time" // 导入 time 包

	"github.com/go-sql-driver/mysql" // 显式导入以使用其配置功能
	"golang.org/x/crypto/ssh"
	gormmysql "gorm.io/driver/mysql" // 修正：正确的 GORM MySQL 驱动
	"gorm.io/gorm"
)

var db *gorm.DB

func init() {
	// --- 1. SSH 服务器配置 ---
	sshHost := "117.72.57.85"
	sshPort := "22"
	sshUser := "root"
	homeDir, _ := os.UserHomeDir()
	sshKeyPath := homeDir + "/.ssh/id_rsa"

	// --- 2. 目标数据库配置 ---
	dbHost := "127.0.0.1"
	dbPort := "3306"

	// --- 3. 数据库认证信息 ---
	dbUser := "lib"
	dbPass := "SYSU123456"
	dbName := "homework2"

	// 创建 SSH 客户端配置
	signer, err := getSSHSigner(sshKeyPath)
	if err != nil {
		log.Fatalf("无法加载SSH私钥: %v", err)
	}

	sshConfig := &ssh.ClientConfig{
		User: sshUser,
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	// 连接到 SSH 服务器
	sshClient, err := ssh.Dial("tcp", net.JoinHostPort(sshHost, sshPort), sshConfig)
	if err != nil {
		log.Fatalf("无法连接到SSH服务器: %v", err)
	}

	// 注册一个自定义的拨号器，它通过 SSH 隧道进行连接
	mysql.RegisterDial("mysql+ssh", func(addr string) (net.Conn, error) {
		// addr 参数会被忽略，因为我们总是连接到隧道另一端的固定地址
		return sshClient.Dial("tcp", net.JoinHostPort(dbHost, dbPort))
	})

	// 创建 MySQL 驱动配置
	mysqlConfig := mysql.Config{
		User:                 dbUser,
		Passwd:               dbPass,
		Net:                  "mysql+ssh",      // 使用我们刚刚注册的网络协议
		Addr:                 "localhost:3306", // 这个地址会被我们的拨号器忽略，但必须填写
		DBName:               dbName,
		ParseTime:            true,
		AllowNativePasswords: true,
		Loc:                  time.Local, // 修正：使用 time.Local
	}

	// 使用新的 DSN 连接数据库
	dsn := mysqlConfig.FormatDSN()
	// 修正：使用正确的驱动包 gormmysql.Open
	db, err = gorm.Open(gormmysql.Open(dsn), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		log.Fatalf("无法连接数据库: %v", err)
	}

	// 自动迁移模型
	err = db.AutoMigrate(
		&model.Book{},
		&model.BookCopy{},
		&model.BorrowRecord{},
		&model.Fine{},
		&model.Publisher{},
		&model.Reader{},
		&model.ReaderCategory{},
		&model.Staff{},
	)
	if err != nil {
		log.Fatalf("自动迁移模型失败: %v", err)
	}
}

// getSSHSigner 从私钥文件创建一个 ssh.Signer
func getSSHSigner(privateKeyPath string) (ssh.Signer, error) {
	key, err := ioutil.ReadFile(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("无法读取私钥文件: %w", err)
	}
	return ssh.ParsePrivateKey(key)
}

// GetDB 返回一个数据库连接实例
func GetDB() *gorm.DB {
	return db
}
