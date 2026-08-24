package store

import "gorm.io/gorm/schema"

// newNamingStrategy 强制使用指定前缀（如 "cdn_"）
func newNamingStrategy(prefix string) schema.NamingStrategy {
	return schema.NamingStrategy{
		TablePrefix:   prefix,
		SingularTable: false,
		NoLowerCase:   false,
	}
}

