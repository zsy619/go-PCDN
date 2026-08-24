package idgen

import (
	"crypto/rand"
	"encoding/base32"
	"strings"
	"time"
)

var crockford = strings.NewReplacer(
	"0", "0", "1", "1", "2", "2", "3", "3",
	"4", "4", "5", "5", "6", "6", "7", "7",
	"8", "8", "9", "9",
	"A", "A", "B", "B", "C", "C", "D", "D", "E", "E", "F", "F",
	"G", "G", "H", "H", "I", "I", "J", "J", "K", "K", "L", "L",
	"M", "M", "N", "N", "O", "0", "P", "P", "Q", "Q", "R", "R",
	"S", "S", "T", "T", "U", "U", "V", "V", "W", "W", "X", "X",
	"Y", "Y", "Z", "2",
)

// New 生成唯一 ID，格式：yyMMdd-XXXXXXXXXXXXXXXX
func New() string {
	t := time.Now().UTC()
	datePart := t.Format("060102")

	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		// 退而求其次使用时间戳
		ts := t.UnixNano()
		for i := 7; i >= 0; i-- {
			buf[i] = byte(ts & 0xff)
			ts >>= 8
		}
	}
	encoded := strings.ToUpper(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf))
	encoded = crockford.Replace(encoded)
	return datePart + "-" + encoded
}

// NewWithPrefix 生成带前缀的 ID（业务可识别）
// prefix: "node", "task", "asgn"
func NewWithPrefix(prefix string) string {
	return prefix + "_" + New()
}
