package store

import (
	"database/sql"
	"fmt"
	"log"
	"regexp"

	_ "github.com/go-sql-driver/mysql"
)

// ensureMySQLDatabase 从 DSN 解析 dbname，先连不指定库，CREATE DATABASE IF NOT EXISTS
func ensureMySQLDatabase(dsn string) error {
	// user:pass@tcp(host:port)/dbname?charset=...&parseTime=...&loc=...
	// 只需要 user:pass@tcp(host:port)/ — 去掉 dbname 与查询串
	re := regexp.MustCompile(`^(.*@tcp\([^)]+\))/[^?]*\??(.*)?$`)
	m := re.FindStringSubmatch(dsn)
	if m == nil {
		return fmt.Errorf("can't parse DSN: %s", dsn)
	}
	rootPrefix := m[1]
	// dbname 在原始字符串中提取（在 / 之后、? 之前）
	dbRe := regexp.MustCompile(`@tcp\([^)]+\)/([^?]+)`)
	dbm := dbRe.FindStringSubmatch(dsn)
	if dbm == nil {
		return fmt.Errorf("can't extract dbname: %s", dsn)
	}
	dbname := dbm[1]
	rootDSN := fmt.Sprintf("%s/?charset=utf8mb4&parseTime=True&loc=Local", rootPrefix)
	db, err := sql.Open("mysql", rootDSN)
	if err != nil {
		return fmt.Errorf("open root mysql: %w", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return fmt.Errorf("ping mysql: %w", err)
	}
	stmt := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", dbname)
	if _, err := db.Exec(stmt); err != nil {
		return fmt.Errorf("create database: %w", err)
	}
	log.Printf("[store] ensured MySQL database: %s", dbname)
	return nil
}
